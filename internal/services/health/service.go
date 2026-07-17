package health

import (
	"context"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) CheckHealth(ctx context.Context, token string, service string) error {
	return nil
}
