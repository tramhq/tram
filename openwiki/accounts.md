---
type: Reference
title: "Sessions and recovery"
description: "Trace sign-in, access control, password reset and session invalidation with their failure paths."
verified:
  - by: openwiki/0.9.0
    at: 2026-12-12T23:12:04.493Z
sources:
  - id: openwiki-source-90134c18a1ea3fa45f00da03
    resource: repo://auth/reset_test.go
  - id: openwiki-source-535d84ab29719edd2cd7cf22
    resource: repo://auth/reset.go
  - id: openwiki-source-3084fb50ea0e0586da024700
    resource: repo://auth/session.go
  - id: openwiki-source-cc6102b9b0ae0fc635cd5223
    resource: repo://blog/app/controllers/drafts.go
  - id: openwiki-source-3e7e0c136151648f900d67f4
    resource: repo://blog/app/controllers/password_resets.go
  - id: openwiki-source-b2bb94d0c2df08db690cadc2
    resource: repo://blog/app/controllers/sessions.go
generated: { by: "tram-batch", at: "2026-12-12T23:12:04.493Z" }
---

# Sessions and recovery

## Where the session lives

Every auth entry point starts with `request` in `auth/session.go`. It calls `ctx.NoStore()` and picks a cookie name: `tram_session`, or `tram_dev_session` when the dev marker environment variable is set. Unless the request is loopback HTTP, the cookie is `Secure` and its name gets a `__Host-` prefix. It is always `HttpOnly`, `Path: "/"` and `SameSite=Lax`.

The browser holds a random token. The `_tram_auth_sessions` table stores only its SHA-256 digest, a `development` flag, an optional `account_id` and `expires_at`. Form tokens are never stored. `form(purpose)` derives them as an HMAC of the session token, using the purposes `"login"`, `"write"` and `"reset"`.

## Sign-in path

1. `SessionsController.Index` in `blog/app/controllers/sessions.go` calls `auth.LoginToken`. If the browser has no live session, `LoginToken` deletes up to 100 expired session rows. It then starts an anonymous session that lasts 10 minutes and returns the `"login"` token. An existing session is reused, so opening another tab cannot log the author out.
2. `SessionsController.Create` calls `auth.SignIn`. `checkLoginForm` returns `app.Forbidden` in these cases:
   - the method is not POST;
   - there is no cookie;
   - the request does not carry exactly one `_csrf` matching the login token;
   - the session has expired.
3. Next, `verify` checks the password. In one transaction, `signIn` then does three things:
   - It updates the account row `WHERE id=$1 AND salt=$2`. If zero rows change, the password was changed in the meantime and the result is `badCredentials`.
   - It revokes the current login session, which may already be signed in. If that does not delete exactly one row, it returns `Forbidden`, so two concurrent requests cannot both redeem it.
   - It inserts a new 8-hour session.

   The cookie is set only after commit.
4. The controller re-renders with 422 for `app.Invalid` errors, returns any other error as is, and otherwise redirects to `/`.

## Access control

`Current` returns a zero `Session` for guests and expired logins. `Require` turns an empty `ID` into `app.Unauthorized`. For any method other than GET, HEAD or OPTIONS, it also requires a single `_csrf` equal to the `"write"` token. A missing, repeated or wrong token gives `app.Forbidden`.

`auth/doc.go` states the HTTP results: a guest POST gets 401 and a bad `_csrf` gets 403. It also notes that hiding a form leaves direct POSTs possible, so `Require` must run before any writes.

`DraftsController` in `blog/app/controllers/drafts.go` is the worked example. Both `Index` and `Create` call `auth.Require` first. `Create` sets `params.AuthorID = session.ID` rather than trusting the form. Validation failures return 422 with `session.FormToken` for the retry. Stale revisions return 409.

`SignOut` rejects non-POST requests with `Forbidden`, runs `Require`, revokes the row and clears the cookie with `MaxAge = -1`.

## Requesting a reset code

`PasswordsController.Create` in `blog/app/controllers/passwords.go` calls `auth.RequestReset`. That function uses the same `checkLoginForm` check, so an expired form surfaces as 403 with "This form expired. Enter your email again to request a code."

`RequestReset` sets a binding cookie named after the session cookie plus `_reset`, with `MaxAge` 600. It reuses the existing value or derives one from `form("reset")`. Inside a transaction it locks the account by email. It then upserts a reset row with these values:

- `digest`: an HMAC of the code keyed by that cookie value;
- `expires_at`: 10 minutes ahead;
- `retry_at`: 1 minute ahead.

The upsert replaces an existing code only once `retry_at` has passed.

Unknown emails, throttling and mail-queue failures all return `nil`. Failures are logged only as `auth: could not queue password reset`. `queueResetMail` refuses messages whose `To` differs from the account email. The controller then redirects to the password-resets page.

## Redeeming the code

`PasswordResetsController.Create` in `blog/app/controllers/password_resets.go` calls `auth.ResetPassword`. That function has the following failure paths:

- An expired form returns `Forbidden`. The controller renders 403 and tells the user to retry with the same code.
- A missing binding cookie, or a code that does not match, returns `invalidCode`. It asks the user to use the original browser or request a new code.
- Mismatched passwords and weak passwords return an invalid error with "Try again with the same code." appended.

On success, one transaction updates the salt and verifier and deletes the reset row. If that delete does not remove exactly one row, it returns `invalidCode`. The transaction then deletes every session for the account and queues the confirmation mail. The controller sets a 60-second `tram_password_changed` cookie scoped to the sessions path and redirects there. `SessionsController.form` shows the notice on GET and clears the cookie.

## What the tests pin down

`auth/reset_test.go` covers the edge cases:

- **TestResetTransactions**: when the confirmation mail fails, the result is 500. The old password still verifies and the existing session still passes `Require`. A retry with whitespace around the code succeeds, after which that session gets 401.
- **TestConcurrentReset**: two simultaneous submissions give one 200 and one 422. Both of the author's sessions are revoked, while another account's session still returns 200.
- **TestResetBrowserAndMode**: a code entered in another browser, or with a cookie relabeled into dev mode, gets 422.
- **TestResetFormRenewal**: an expired anonymous session gets 403. A fresh login form plus a throttled re-request keeps the original code valid.

## In this guide

- [Run the reference blog](quickstart.md)
