package authemail

import (
	"context"

	"github.com/zzzz417/acking/services/identity/internal/platform/emailx"
)

// EmailStore adapts verification-code requests to the asynchronous mailer.
type EmailStore struct {
	mailer *emailx.Mailer
}

// NewEmailStore borrows a running mailer without taking ownership of its worker or connections.
// e must be non-nil and remain open while the adapter is used.
func NewEmailStore(e *emailx.Mailer) *EmailStore {
	return &EmailStore{
		mailer: e,
	}
}

// SendCode enqueues an HTML email containing code for the supplied recipients.
// A nil error confirms task submission, not SMTP acceptance or recipient delivery.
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
