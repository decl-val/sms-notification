package provider2

import log "notification/pkg/logger"

func (k provider2) SendWithTemplate(receptor string, params ...string) error {
	k.logger.Info("template sent", log.J{
		"receptor": receptor,
	})
	return nil
}
