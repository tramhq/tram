package mailers

import (
	"github.com/tramhq/tram/auth"
	"github.com/tramhq/tram/mail"
)

func PasswordReset(account auth.Account, code string) mail.Message {
	return mail.Message{
		From:    "accounts@example.test",
		To:      account.Email,
		Subject: "Your password reset code",
		Text: code + "\n\nPaste this code into the browser where you requested it within 10 minutes. You can use it once." +
			"\n\nNever share this code. If you didn't request a password reset, ignore this email.",
	}
}

func PasswordChanged(account auth.Account) mail.Message {
	return mail.Message{
		From:    "accounts@example.test",
		To:      account.Email,
		Subject: "Your password has changed",
		Text:    "Your password changed and we signed you out on all devices. If you didn't make this change, reset your password right away.",
	}
}
