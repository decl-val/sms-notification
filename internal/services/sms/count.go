package sms

import (
	"context"
	"time"
)

func (s Service) CountSince(ctx context.Context, since time.Time) (int, error) {
	return s.smsRepository.CountSince(ctx, since)
}
