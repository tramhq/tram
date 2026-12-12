package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/tramhq/tram/db"
	"golang.org/x/term"
)

type command struct {
	context.Context
	database *db.Database
}

func (c command) DB() db.Executor { return c.database.DB }

// AddAccount reads an email address followed by a password from stdin.
// In a terminal the password is entered without echo.
func AddAccount(ctx context.Context, database *db.Database, development bool) error {
	return addAccount(command{ctx, database}, development, os.Stdin)
}

func addAccount(ctx command, development bool, stdin *os.File) error {
	fd := int(stdin.Fd())
	tty := term.IsTerminal(fd)
	if tty {
		fmt.Fprint(os.Stderr, "Email: ")
	}
	input := bufio.NewScanner(io.LimitReader(stdin, maxEmail+maxPassword+5))
	if !input.Scan() || len(input.Bytes()) > maxEmail {
		return errors.New("auth: expected an email address on the first line")
	}
	email := input.Text()
	var password string
	if tty {
		fmt.Fprint(os.Stderr, "Password (at least 15 characters): ")
		value, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return errors.New("auth: could not read password")
		}
		password = string(value)
	} else {
		if !input.Scan() || input.Err() != nil {
			return errors.New("auth: expected a password on the second line")
		}
		password = input.Text()
	}
	_, err := Create(ctx, email, password, development)
	return err
}
