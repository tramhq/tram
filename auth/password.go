package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/tramhq/tram/db"
	"github.com/tramhq/tram/mail"
	"golang.org/x/crypto/argon2"
)

type Account struct{ ID, Email string }

const (
	maxEmail       = 254
	maxPassword    = 1024
	badCredentials = db.Invalid("Email or password was incorrect.")
)

// Bound memory use even when many accounts are signing in at once.
var hashing = make(chan struct{}, 2)

// These parameters belong to tram:auth:v1. A change needs a migration
// that keeps the old verifier readable until the next successful sign-in.
func hash(ctx context.Context, password string, salt []byte) ([]byte, error) {
	select {
	case hashing <- struct{}{}:
		defer func() { <-hashing }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32), nil
}

func address(input string) string {
	if len(input) > maxEmail || db.ValidateText(input) != nil {
		return ""
	}
	email := strings.TrimSpace(input)
	if !mail.ValidAddress(email) {
		return ""
	}
	return strings.ToLower(email)
}

// Create provisions a new account. Development and deployed accounts
// have distinct IDs even if their email addresses are identical.
func Create(ctx db.Context, email, password string, development bool) (Account, error) {
	email = address(email)
	if email == "" {
		return Account{}, db.Invalid("Enter a valid ASCII email address.")
	}
	salt, verifier, err := newPassword(ctx, password)
	if err != nil {
		return Account{}, err
	}
	account := Account{ID: rand.Text(), Email: email}
	result, err := ctx.DB().ExecContext(ctx, `INSERT INTO _tram_auth_accounts (id, email, development, salt, verifier)
		VALUES ($1, $2, $3, $4, $5) ON CONFLICT (development, email) DO NOTHING`, account.ID, email, development, salt, verifier)
	if err != nil {
		return Account{}, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return Account{}, err
	}
	if n == 0 {
		return Account{}, db.Invalid("An account already exists for that address.")
	}
	return account, nil
}

func newPassword(ctx context.Context, password string) (salt, verifier []byte, err error) {
	if len(password) > maxPassword || db.ValidateText(password) != nil || strings.ContainsAny(password, "\r\n") || utf8.RuneCountInString(password) < 15 {
		return nil, nil, db.Invalid("Use a single-line password of at least 15 characters and at most 1024 bytes.")
	}
	salt = make([]byte, 16)
	rand.Read(salt)
	verifier, err = hash(ctx, password, salt)
	return salt, verifier, err
}

// Every password change must generate a fresh salt. It also identifies
// the credential version verified before the session transaction.
type passwordProof struct {
	id   string
	salt []byte
}

// Reserve a try before hashing. Concurrent requests and server restarts
// share the same limit. Unknown and throttled accounts do dummy work
// without creating rows for attacker-controlled email addresses.
func verify(ctx db.Context, email, password string, development bool, now int64) (passwordProof, error) {
	if len(password) > maxPassword {
		return passwordProof{}, badCredentials
	}
	var id string
	salt, expected := make([]byte, 16), make([]byte, 32)
	err := ctx.DB().QueryRowContext(ctx, `UPDATE _tram_auth_accounts SET
		attempts = CASE WHEN retry_at <= $1 THEN 1 ELSE attempts + 1 END,
		retry_at = CASE WHEN retry_at <= $1 THEN $2 ELSE retry_at END
		WHERE email = $3 AND development = $4 AND (retry_at <= $1 OR attempts < 5)
		RETURNING id, salt, verifier`, now, now+60, address(email), development).Scan(&id, &salt, &expected)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return passwordProof{}, err
	}
	actual, err := hash(ctx, password, salt)
	if err != nil {
		return passwordProof{}, err
	}
	if subtle.ConstantTimeCompare(actual, expected) != 1 || id == "" {
		return passwordProof{}, badCredentials
	}
	return passwordProof{id: id, salt: salt}, nil
}
