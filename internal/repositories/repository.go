package repositories

import (
	"context"
	"notification/internal/domain"
	"notification/internal/model"
	"time"

	"gorm.io/gorm"
)

type CommonBehaviourRepository[T model.DbModel, K domain.Domain] interface {
	ByID(ctx context.Context, id uint) (K, error)
	ByField(ctx context.Context, field string, id uint) (K, error)
	Save(ctx context.Context, model *T) error
}

type ProviderRepository interface {
	CommonBehaviourRepository[model.Provider, domain.Provider]
	ToggleActivationStatus(ctx context.Context, id uint, status bool) error
	GetAll(ctx context.Context) ([]domain.Provider, error)
	GetByID(ctx context.Context, id uint) (domain.Provider, error)
	GetActiveProviderByType(ctx context.Context, providerType domain.ProviderType) (domain.Provider, error)
}

type SmsRepository interface {
	CommonBehaviourRepository[model.SMS, domain.SMS]
	ClaimForDelivery(ctx context.Context, id uint) (bool, error)
	MarkSent(ctx context.Context, id uint) error
	MarkRetry(ctx context.Context, id uint) error
	Create(ctx context.Context, sms domain.SMS) (domain.SMS, error)
	Accept(ctx context.Context, sms domain.SMS, price uint) (domain.SMS, error)
	FailAndRefund(ctx context.Context, id, clientID, amount uint) error
	ExpireAndRefund(ctx context.Context, id, clientID, amount uint) error
	GetByID(ctx context.Context, id uint) (domain.SMS, error)
	CountSince(ctx context.Context, since time.Time) (int, error)
	WithDB(db *gorm.DB) SmsRepository
}

type TemplateRepository interface {
	CommonBehaviourRepository[model.Template, domain.Template]
	FindByCode(ctx context.Context, code string) (domain.Template, error)
	Create(ctx context.Context, tmpl domain.Template) (domain.Template, error)
	Update(ctx context.Context, tmpl domain.Template) error
	GetAll(ctx context.Context) ([]domain.Template, error)
	GetByID(ctx context.Context, id uint) (domain.Template, error)
}

type ClientRepository interface {
	CommonBehaviourRepository[model.Client, domain.Client]
	GetClientByApiKey(ctx context.Context, apiKey string) (domain.Client, error)
	UpdateBalance(ctx context.Context, amount uint, clientId uint) error
	WithDB(db *gorm.DB) ClientRepository
}
