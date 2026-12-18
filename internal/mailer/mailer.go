// Package mailer: managing emails
package mailer

import "embed"

const (
	FromName            = "task manager"
	maxRetires          = 3
	UserWelcomeTemplate = "user_invitation.tmpl"
)

//go:embed "templates"
var FS embed.FS

type Client interface {
	Send(template, usernameme, email string, data any, isDev bool) error
}
