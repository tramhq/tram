package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
)

const (
	resetLifetime = 10 * time.Minute
	retryCode     = " Try again with the same code."
	invalidCode   = db.Invalid("This code is invalid or has expired. Use the browser where you requested it or request a new code.")
)

// Keep the browser proof independent of the login form's remaining lifetime.
// Concurrent first requests derive the same secret. Reuse it across retries
// and form renewals so a throttled request cannot strand an earlier code.
func (b browser) resetCookie(ctx *app.Context) http.Cookie {
	cookie := b.cookie
	cookie.Name += "_reset"
	cookie.MaxAge = int(resetLifetime / time.Second)
	cookie.Value = ctx.Cookie(cookie.Name)
	return cookie
}

func resetDigest(secret, code string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

// RequestReset queues a single-use code for the requesting browser.
// Each code lasts ten minutes. A new request after a minute replaces it.
// Submit a LoginToken form on both this request and ResetPassword.
// The same response covers unknown accounts, throttling and queue failures.
// The builder must address its message to the supplied account.
func RequestReset(ctx *app.Context, email string, build func(Account, string) mail.Message) error {
	b := request(ctx)
	if err := b.checkLoginForm(ctx); err != nil {
		return err
	}
	cookie := b.resetCookie(ctx)
	if cookie.Value == "" {
		cookie.Value = b.form("reset")
	}
	ctx.SetCookie(&cookie)

	err := ctx.Transaction(func(tx *app.Tx) error {
		// Take the account lock first, just as in sign-in and redemption.
		var a Account
		err := tx.DB().QueryRowContext(tx, `UPDATE _tram_auth_accounts SET attempts=attempts
			WHERE email=$1 AND development=$2 RETURNING id, email`, address(email), b.development).Scan(&a.ID, &a.Email)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		code := rand.Text()
		now := time.Now()
		result, err := tx.DB().ExecContext(tx, `INSERT INTO _tram_auth_resets (account_id, digest, expires_at, retry_at)
			VALUES ($1, $2, $3, $4) ON CONFLICT (account_id) DO UPDATE SET
			digest=excluded.digest, expires_at=excluded.expires_at, retry_at=excluded.retry_at
			WHERE _tram_auth_resets.retry_at <= $5`, a.ID, resetDigest(cookie.Value, code),
			now.Add(resetLifetime).Unix(), now.Add(time.Minute).Unix(), now.Unix())
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 0 {
			return err
		}
		return queueResetMail(tx, a, build(a, code))
	})
	if err != nil {
		// Never include the address, message or underlying driver error.
		log.Print("auth: could not queue password reset")
	}
	return nil
}

func queueResetMail(tx *app.Tx, a Account, m mail.Message) error {
	if m.To != a.Email || m.DeliverLater(tx) != nil {
		return errors.New("auth: could not queue password mail")
	}
	return nil
}

// ResetPassword changes the password, revokes every session for this
// account and queues a confirmation together. Sign-in is a separate step.
func ResetPassword(ctx *app.Context, code, password, confirmation string, build func(Account) mail.Message) error {
	b := request(ctx)
	if err := b.checkLoginForm(ctx); err != nil {
		return err
	}
	secret := b.resetCookie(ctx).Value
	if secret == "" {
		return invalidCode
	}
	digest := resetDigest(secret, strings.TrimSpace(code))
	var a Account
	err := ctx.DB().QueryRowContext(ctx, `SELECT a.id, a.email FROM _tram_auth_accounts a
		JOIN _tram_auth_resets r ON a.id=r.account_id
		WHERE r.digest=$1 AND a.development=$2 AND r.expires_at > $3`, digest, b.development, time.Now().Unix()).Scan(&a.ID, &a.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return invalidCode
	}
	if err != nil {
		return err
	}
	if password != confirmation {
		return db.Invalid("Passwords do not match." + retryCode)
	}
	salt, verifier, err := newPassword(ctx, password)
	if err != nil {
		var invalid db.Invalid
		if errors.As(err, &invalid) {
			return invalid + retryCode
		}
		return err
	}
	return ctx.Transaction(func(tx *app.Tx) error {
		_, err := tx.DB().ExecContext(tx, `UPDATE _tram_auth_accounts SET salt=$1, verifier=$2,
			attempts=0, retry_at=0 WHERE id=$3`, salt, verifier, a.ID)
		if err != nil {
			return err
		}
		// The code could have expired, been replaced or already been used
		// while we hashed the password and waited for the account lock.
		result, err := tx.DB().ExecContext(tx, `DELETE FROM _tram_auth_resets
			WHERE account_id=$1 AND digest=$2 AND expires_at > $3`, a.ID, digest, time.Now().Unix())
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return invalidCode
		}
		if _, err := tx.DB().ExecContext(tx, "DELETE FROM _tram_auth_sessions WHERE account_id=$1", a.ID); err != nil {
			return err
		}
		return queueResetMail(tx, a, build(a))
	})
}
