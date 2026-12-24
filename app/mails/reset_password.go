package mails

import (
	"context"

	"go.laravel.com/mail"
)

type ResetPassword struct {
	Name string
	URL  string
}

func (m ResetPassword) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Crea una contraseña nueva", View: "mails.reset-password", Data: m}
}
