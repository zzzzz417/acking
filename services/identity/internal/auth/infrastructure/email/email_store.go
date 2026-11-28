package authemail

import (
	"context"

	"github.com/zzzz417/acking/services/identity/internal/platform/emailx"
)

type EmailStore struct {
	mailer *emailx.Mailer
}

func NewEmailStore(e *emailx.Mailer) *EmailStore {
	return &EmailStore{
		mailer: e,
	}
}

func (e *EmailStore) SendCode(c context.Context, emails []string, code string) error {
	ep := &emailx.EmailPayload{
		To:      emails,
		Subject: "123",
		Body:    code,
		Type:    "text/html",
		CC:      nil,
		BCC:     nil,
	}
	err := e.mailer.EnqueueForSendEmail(c, ep)
	if err != nil {
		return err
	}
	return nil
}
