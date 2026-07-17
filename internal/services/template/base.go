package template

import (
	"context"
	"notification/internal/config"
	"notification/internal/domain"
	"notification/internal/dto"
	"notification/internal/tasks"

	log "notification/pkg/logger"
)

type Bus interface {
	Enqueue(msg dto.Message, queue tasks.QueueType, priority tasks.Priority) error
}

type smsRepository interface {
	Create(c context.Context, sms domain.SMS) (domain.SMS, error)
	Accept(c context.Context, sms domain.SMS, price uint) (domain.SMS, error)
	FailAndRefund(c context.Context, id, clientID, amount uint) error
}
type clientRepository interface {
	UpdateBalance(ctx context.Context, amount uint, clientId uint) error
	ByID(ctx context.Context, id uint) (domain.Client, error)
}

type templateRepository interface {
	FindByCode(c context.Context, code string) (domain.Template, error)
	GetAll(ctx context.Context) ([]domain.Template, error)
	Update(ctx context.Context, tmpl domain.Template) error
	Create(ctx context.Context, tmpl domain.Template) (domain.Template, error)
}

type providerRepository interface {
	ByID(ctx context.Context, id uint) (domain.Provider, error)
}

type Service struct {
	ClientRepository   clientRepository
	SmsRepository      smsRepository
	TemplateRepository templateRepository
	providerRepository providerRepository
	bus                Bus
	messagesTTL        config.MessagesTTL

	logger log.Logger
}

func New(
	cr clientRepository,
	sr smsRepository,
	tr templateRepository,
	redisBus Bus,
	pr providerRepository,
	msgTtl config.MessagesTTL,
	logger log.Logger,
) Service {
	return Service{
		ClientRepository:   cr,
		SmsRepository:      sr,
		TemplateRepository: tr,
		providerRepository: pr,
		bus:                redisBus,
		messagesTTL:        msgTtl,
		logger:             logger,
	}
}
