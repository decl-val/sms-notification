package model

import (
	"notification/internal/domain"
	"time"
)

type Client struct {
	ID        uint      `gorm:"column:id"`
	Balance   uint      `gorm:"column:balance"`
	IsActive  bool      `gorm:"column:is_active"`
	Name      string    `gorm:"column:name"`
	ApiKey    string    `gorm:"column:api_key"`
	IsExpress bool      `gorm:"column:is_express"`
	IsVip     bool      `gorm:"column:is_vip"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (c Client) TableName() string {
	return "clients"
}

func (c Client) ToDomain() domain.Domain {
	return domain.Client{
		ID:        c.ID,
		Username:  c.Name,
		Balance:   c.Balance,
		Token:     c.ApiKey,
		IsVip:     c.IsVip,
		IsExpress: c.IsExpress,
		IsActive:  c.IsActive,
	}
}
