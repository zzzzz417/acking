package service

import "context"

type CodeService interface {
	SendCode(c context.Context, emails []string, code string) error
}

type userService interface {
}

type clientService interface {
}

type redisStore interface {
	SetCode(c context.Context, code string, email string) error
	SetCodeWithCancel(c context.Context, code string, email string) (func() error, error)
	UnsetCode(c context.Context, email string) error
}
