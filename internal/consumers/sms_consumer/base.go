package sms_consumer

import (
	"notification/internal/config"
	"notification/internal/factories/sms_resolver"
	"notification/internal/repositories"

	log "notification/pkg/logger"

	"gorm.io/gorm"
)

type Consumer struct {
	smsRepository    repositories.SmsRepository
	clientRepository repositories.ClientRepository
	db               *gorm.DB
	providerResolver sms_resolver.Resolver
	cfg              config.SMSProvider
	logger           log.Logger
}

func New(cfg config.SMSProvider, logger log.Logger, smsRepo repositories.SmsRepository, clientRepo repositories.ClientRepository, db *gorm.DB, resolver sms_resolver.Resolver) Consumer {
	return Consumer{
		smsRepository:    smsRepo,
		clientRepository: clientRepo,
		db:               db,
		providerResolver: resolver,
		logger:           logger,
		cfg:              cfg,
	}
}
