package provider2

import (
	log "notification/pkg/logger"
	"notification/pkg/smsproviders"
)

type provider2 struct {
	logger log.Logger
}

func NewProvider2(logger log.Logger) smsproviders.SmsSender {
	return provider2{logger: logger}
}
