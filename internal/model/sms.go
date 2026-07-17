package model

import (
	"notification/internal/domain"
	"time"
)

type SMS struct {
	ID     uint   `gorm:"column:id"`
	Mobile string `gorm:"column:mobile"`

	ClientID uint   `gorm:"column:client_id"`
	Client   Client `gorm:"foreignKey:ClientID"`

	ProviderId uint     `gorm:"column:provider_id"`
	Provider   Provider `gorm:"foreignKey:provider_id"`

	TemplateID uint     `gorm:"column:template_id"`
	Template   Template `gorm:"foreignKey:template_id"`

	Content   string    `gorm:"column:content"`
	Status    string    `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
	ExpiredAt time.Time `gorm:"column:expired_at"`
}

func (s SMS) TableName() string {
	return "sms"
}

func (s SMS) ToDomain() domain.Domain {
	var domainClient domain.Client
	if s.Client.ID != 0 {
		if dc, ok := s.Client.ToDomain().(domain.Client); ok {
			domainClient = dc
		}
	}

	return domain.SMS{
		ID:         s.ID,
		Mobile:     s.Mobile,
		Content:    s.Content,
		Status:     domain.NotificationStatus(s.Status),
		ProviderId: s.ProviderId,
		TemplateID: s.TemplateID,
		ExpiredAt:  s.ExpiredAt,
		Client:     domainClient, // Securely passed over to the domain layer
	}
}
