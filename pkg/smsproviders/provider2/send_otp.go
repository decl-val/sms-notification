package provider2

import log "notification/pkg/logger"

func (k provider2) SendOTP(receptor string, otpCode int) error {
	k.logger.Info("otp sent", log.J{
		"receptor": receptor,
	})
	return nil
}
