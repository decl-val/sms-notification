package provider2

import log "notification/pkg/logger"

func (k provider2) SendSms(receptor, text string) error {
	k.logger.Info("sms sent", log.J{
		"receptor": receptor,
	})
	return nil
}
