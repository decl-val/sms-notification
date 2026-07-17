package provider1

import log "notification/pkg/logger"

func (gd provider1) SendWithTemplate(receptor string, params ...string) error {
	gd.logger.Info("template sent", log.J{
		"receptor": receptor,
	})
	return nil
}
