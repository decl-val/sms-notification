package provider1

import (
	log "notification/pkg/logger"
	"notification/pkg/smsproviders"
)

type provider1 struct {
	logger log.Logger
}

func NewProvider1(logger log.Logger) smsproviders.SmsSender {
	return provider1{logger: logger}
}
