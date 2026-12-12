package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/tramhq/tram/app"
	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/internal/serve"
)

// Session exposes the account ID, never the bearer credential.
type Session struct{ ID, Email, FormToken string }

type browser struct {
	development bool
	cookie      http.Cookie
	token       string
}

func request(ctx *app.Context) browser {
	ctx.NoStore()
	development := os.Getenv(serve.DevMarkerEnv) != ""
	name := "tram_session"
	if development {
		name = "tram_dev_session"
	}
	secure := !ctx.LoopbackHTTP()
	if secure {
		name = "__Host-" + name
	}
	return browser{development: development, token: ctx.Cookie(name), cookie: http.Cookie{
		Name: name, Secure: secure, HttpOnly: true, Path: "/", SameSite: http.SameSiteLaxMode,
	}}
}

func (b browser) digest() []byte {
	sum := sha256.Sum256([]byte(b.token))
	return sum[:]
}

// Derive independent login and write tokens without storing another secret.
func (b browser) form(purpose string) string {
	mac := hmac.New(sha256.New, []byte(b.token))
	mac.Write([]byte(purpose))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func checkForm(ctx *app.Context, expected string) error {
	values, err := ctx.Form()
	if err != nil {
		return err
	}
	tokens := values["_csrf"]
	if len(tokens) != 1 || !hmac.Equal([]byte(tokens[0]), []byte(expected)) {
		return app.Forbidden
	}
	return nil
}

func (b browser) lookup(ctx db.Context) (Session, bool, error) {
	if b.token == "" {
		return Session{}, false, nil
	}
	var s Session
	err := ctx.DB().QueryRowContext(ctx, `SELECT COALESCE(a.id, ''), COALESCE(a.email, '')
		FROM _tram_auth_sessions s LEFT JOIN _tram_auth_accounts a
		ON a.id = s.account_id AND a.development = s.development
		WHERE s.digest = $1 AND s.development = $2 AND s.expires_at > $3`, b.digest(), b.development, time.Now().Unix()).Scan(&s.ID, &s.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, err
	}
	if s.ID != "" {
		s.FormToken = b.form("write")
	}
	return s, true, nil
}

// Current returns the zero session for a guest or expired login.
func Current(ctx *app.Context) (Session, error) {
	s, _, err := request(ctx).lookup(ctx)
	return s, err
}

// Require checks the account and, for writes, a single session-bound
// _csrf value in the request body. Check this before performing work.
func Require(ctx *app.Context) (Session, error) {
	s, err := Current(ctx)
	if err != nil {
		return Session{}, err
	}
	if s.ID == "" {
		return Session{}, app.Unauthorized
	}
	switch ctx.Method() {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
	default:
		if err := checkForm(ctx, s.FormToken); err != nil {
			return Session{}, err
		}
	}
	return s, nil
}

func (b *browser) start(ctx db.Context, accountID string) error {
	lifetime := 10 * time.Minute
	if accountID != "" {
		lifetime = 8 * time.Hour
	}
	b.token = rand.Text()
	b.cookie.Value = b.token
	b.cookie.MaxAge = int(lifetime / time.Second)
	_, err := ctx.DB().ExecContext(ctx, `INSERT INTO _tram_auth_sessions (digest, development, account_id, expires_at)
		VALUES ($1, $2, NULLIF($3, ''), $4)`, b.digest(), b.development, accountID, time.Now().Add(lifetime).Unix())
	return err
}

// LoginToken starts a short-lived anonymous session if needed. Reuse
// an existing session so opening another tab cannot log the author out.
func LoginToken(ctx *app.Context) (string, error) {
	b := request(ctx)
	_, exists, err := b.lookup(ctx)
	if err != nil {
		return "", err
	}
	if !exists {
		if _, err := ctx.DB().ExecContext(ctx, `DELETE FROM _tram_auth_sessions WHERE digest IN
			(SELECT digest FROM _tram_auth_sessions WHERE expires_at <= $1 ORDER BY expires_at LIMIT 100)`, time.Now().Unix()); err != nil {
			return "", err
		}
		if err := b.start(ctx, ""); err != nil {
			return "", err
		}
		ctx.SetCookie(&b.cookie)
	}
	return b.form("login"), nil
}

func (b browser) revoke(ctx db.Context) error {
	result, err := ctx.DB().ExecContext(ctx, `DELETE FROM _tram_auth_sessions
		WHERE digest = $1 AND development = $2 AND expires_at > $3`, b.digest(), b.development, time.Now().Unix())
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return app.Forbidden
	}
	return nil
}

func (b browser) checkLoginForm(ctx *app.Context) error {
	if ctx.Method() != http.MethodPost || b.token == "" {
		return app.Forbidden
	}
	if err := checkForm(ctx, b.form("login")); err != nil {
		return err
	}
	_, exists, err := b.lookup(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return app.Forbidden
	}
	return nil
}

// SignIn consumes the login session and issues a fresh credential only
// after commit. Two concurrent requests cannot both redeem one session.
func SignIn(ctx *app.Context, email, password string) error {
	b := request(ctx)
	if err := b.checkLoginForm(ctx); err != nil {
		return err
	}
	proof, err := verify(ctx, email, password, b.development, time.Now().Unix())
	if err != nil {
		return err
	}
	return b.signIn(ctx, proof)
}

func (b browser) signIn(ctx *app.Context, proof passwordProof) error {
	err := ctx.Transaction(func(tx *app.Tx) error {
		// Lock the account before touching sessions. A password change
		// either invalidated this proof or will revoke the new session.
		result, err := tx.DB().ExecContext(tx, `UPDATE _tram_auth_accounts SET attempts=0, retry_at=0
			WHERE id=$1 AND salt=$2`, proof.id, proof.salt)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return badCredentials
		}
		if err := b.revoke(tx); err != nil {
			return err
		}
		return b.start(tx, proof.id)
	})
	if err != nil {
		return err
	}
	ctx.SetCookie(&b.cookie)
	return nil
}

// SignOut revokes the current session before clearing the cookie.
func SignOut(ctx *app.Context) error {
	if ctx.Method() != http.MethodPost {
		return app.Forbidden
	}
	if _, err := Require(ctx); err != nil {
		return err
	}
	b := request(ctx)
	if err := b.revoke(ctx); err != nil {
		return err
	}
	b.cookie.MaxAge = -1
	ctx.SetCookie(&b.cookie)
	return nil
}
