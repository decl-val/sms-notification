package provider1

import log "notification/pkg/logger"

func (gd provider1) SendSms(receptor, text string) error {
	gd.logger.Info("sms sent", log.J{
		"receptor": receptor,
	})
	return nil
}
