package sms_consumer

import (
	"context"
	"errors"
	"fmt"
	"notification/internal/constants"
	"notification/internal/domain"
	"notification/internal/dto"
	"notification/pkg/smsproviders"
	"strconv"
	"time"

	log "notification/pkg/logger"
)

type send func(context.Context, domain.SMS, dto.Message, smsproviders.SmsSender) error

func (c Consumer) Consume(ctx context.Context, message dto.Message, retry, maxRetry int) error {
	// Retry/idempotency contract:
	//   - Terminal database states (sent, failed, expired) are never processed again.
	//   - FailAndRefund is an atomic, idempotent transition, so retries cannot
	//     refund the same SMS more than once.
	//   - The provider call itself is NOT exactly-once yet. If the provider accepts
	//     the SMS but persisting the sent status fails, Asynq may retry and send a
	//     duplicate. Provider adapters must accept message.Id as an idempotency key
	//     before this queued task can be considered fully retry-safe.
	c.logger.Info("consuming sms message", log.J{
		"id": message.Id,
	})
	sms, err := c.smsRepository.GetByID(ctx, message.Id)
	if err != nil {
		c.logger.Error("failed to get sms", log.J{
			"providerName": message.ProviderName,
			"error":        err.Error(),
			"id":           message.Id,
		})
		if errors.Is(err, constants.ErrSmsNotFound) {
			return nil
		}
		return err
	}

	if sms.Status == domain.NotificationStatusExpired ||
		sms.Status == domain.NotificationStatusFailed ||
		sms.Status == domain.NotificationStatusSent {
		c.logger.Warn("skip send sms because of wrong state of status", log.J{
			"id":     sms.ID,
			"status": sms.Status.String(),
		})
		return constants.ErrWrongStatus
	}
	expired, err := c.isMessageExpired(ctx, sms)
	if err != nil {
		return err
	}
	if expired {
		return constants.ErrExpiryReached
	}

	driver, err := c.providerResolver.ResolveSmsProvider(domain.Provider{Name: message.ProviderName})
	if err != nil {
		c.logger.Error("failed to resolve sms provider", log.J{
			"providerName": message.ProviderName,
			"error":        err.Error(),
		})
		return err
	}

	var sendFunc send
	switch message.SmsType {
	case constants.SMS_TYPE_OTP:
		sendFunc = c.sendOtp
	case constants.SMS_TYPE_SMS:
		sendFunc = c.sendSms
	default:
		return constants.ErrUnsupportedSmsType
	}

	// Claim immediately before the external side effect. Preparation failures
	// above remain retriable without leaving the SMS stuck in processing.
	claimed, err := c.smsRepository.ClaimForDelivery(ctx, sms.ID)
	if err != nil {
		return err
	}
	if !claimed {
		return constants.ErrWrongStatus
	}

	err = sendFunc(ctx, sms, message, driver)
	if err == nil {
		err = c.smsRepository.MarkSent(ctx, sms.ID)

		if err != nil {
			c.logger.Error("failed to update sms status", log.J{
				"error": err.Error(),
				"id":    sms.ID,
			})
			return err
		}

		c.logger.Info("sms send", log.J{
			"id": sms.ID,
		})
		return nil
	}

	var status domain.NotificationStatus
	if retry >= 0 && retry < maxRetry {
		status = domain.NotificationStatusRetry
	} else {
		status = domain.NotificationStatusFailed
	}

	var updateErr error
	if status == domain.NotificationStatusFailed {
		updateErr = c.smsRepository.FailAndRefund(ctx, sms.ID, sms.Client.ID, constants.SmsPrice)
	} else {
		updateErr = c.smsRepository.MarkRetry(ctx, sms.ID)
	}
	if updateErr != nil {
		c.logger.Error("failed to update sms status", log.J{
			"error": updateErr.Error(),
			"id":    sms.ID,
		})
		return updateErr
	}
	if status == domain.NotificationStatusFailed {
		c.logger.Warn("backoff from retrying sms notification", log.J{
			"id": sms.ID,
		})
		return constants.ErrBackOffRetry
	}

	return err
}

func (c Consumer) sendOtp(_ context.Context, sms domain.SMS, message dto.Message, driver smsproviders.SmsSender) error {
	if message.Type == dto.TemplateTypeRow {
		if err := driver.SendSms(sms.Mobile, sms.Content); err != nil {
			return err
		}
		return nil
	}
	if len(message.Params) == 0 {
		return constants.ErrParamsAreNotProvided
	}
	code, err := strconv.Atoi(message.Params[0])
	if err != nil {
		c.logger.Error("failed to convert opt code to integer", log.J{
			"error": err.Error(),
		})
		return fmt.Errorf("failed to convert to integer: %w", err)
	}

	if err := driver.SendOTP(sms.Mobile, code); err != nil {
		return err
	}

	return nil
}

func (c Consumer) sendSms(_ context.Context, sms domain.SMS, message dto.Message, driver smsproviders.SmsSender) error {
	if message.Type == dto.TemplateTypeRow {
		if err := driver.SendSms(sms.Mobile, sms.Content); err != nil {
			return err
		}
		return nil
	}

	if err := driver.SendWithTemplate(sms.Mobile, message.Params...); err != nil {
		return err
	}

	return nil
}

func (c Consumer) isMessageExpired(ctx context.Context, sms domain.SMS) (bool, error) {
	if sms.ExpiredAt.After(time.Now()) {
		return false, nil
	}

	log.Warn("sms expiration reached before sending", log.J{
		"sms_id": sms.ID,
	})
	if err := c.smsRepository.ExpireAndRefund(ctx, sms.ID, sms.Client.ID, constants.SmsPrice); err != nil {
		c.logger.Error("failed to update sms status", log.J{
			"error": err.Error(),
		})
		return true, err
	}

	return true, nil
}
