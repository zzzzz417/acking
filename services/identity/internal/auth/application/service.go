package service

import (
	"context"

	"github.com/zzzz417/acking/services/pkg/utils"
)

type Service struct {
	codes   CodeService
	users   userService
	clients clientService
	store   redisStore
}

func NewService(
	codes CodeService,
	store redisStore,
) *Service {
	return &Service{
		codes: codes,
		store: store,
	}
}

func (s *Service) Register(ctx context.Context, email string) error {

	return nil
}

func (s *Service) SendEmailVerifyCode(ctx context.Context, email string) error {
	code, err := utils.RandCodes(6)
	if err != nil {
		return err
	}
	cancel, err := s.store.SetCodeWithCancel(ctx, code, email)
	if err != nil {
		return err
	}
	if err := s.codes.SendCode(ctx, []string{email}, code); err != nil {
		cancel()
		return err
	}
	return nil
}
