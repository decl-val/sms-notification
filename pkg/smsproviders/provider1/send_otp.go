package provider1

import log "notification/pkg/logger"

func (gd provider1) SendOTP(receptor string, otpCode int) error {
	gd.logger.Info("otp sent", log.J{
		"receptor": receptor,
	})
	return nil
}
