package repositories

import (
	"context"
	"errors"
	"notification/internal/constants"
	"notification/internal/domain"
	"notification/internal/model"
	"time"

	"gorm.io/gorm"
)

type smsRepository struct {
	CommonBehaviourRepository[model.SMS, domain.SMS]
	db *gorm.DB
}

func NewSmsRepository(db *gorm.DB) SmsRepository {
	return smsRepository{
		CommonBehaviourRepository: NewCommonBehaviour[model.SMS, domain.SMS](db),
		db:                        db,
	}
}

func (s smsRepository) Create(ctx context.Context, sms domain.SMS) (domain.SMS, error) {
	return s.create(ctx, s.db, sms)
}

func (s smsRepository) Accept(ctx context.Context, sms domain.SMS, price uint) (domain.SMS, error) {
	var accepted domain.SMS
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.Client{}).
			Where("id = ? AND balance >= ?", sms.Client.ID, price).
			Update("balance", gorm.Expr("balance - ?", price))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return constants.ErrInsufficientBalance
		}

		var err error
		accepted, err = s.create(ctx, tx, sms)
		return err
	})
	if err != nil {
		return domain.SMS{}, err
	}

	return accepted, nil
}

func (s smsRepository) create(ctx context.Context, db *gorm.DB, sms domain.SMS) (domain.SMS, error) {
	mSms := model.SMS{
		Mobile:     sms.Mobile,
		ClientID:   sms.Client.ID,
		Content:    sms.Content,
		Status:     sms.Status.String(),
		ProviderId: sms.ProviderId,
		TemplateID: sms.TemplateID,
		ExpiredAt:  sms.ExpiredAt,
	}

	if err := db.WithContext(ctx).Create(&mSms).Error; err != nil {
		return domain.SMS{}, err
	}

	ds := mSms.ToDomain().(domain.SMS)

	return ds, nil
}

func (s smsRepository) GetByID(ctx context.Context, id uint) (domain.SMS, error) {
	var mSms model.SMS
	err := s.db.WithContext(ctx).Preload("Client").First(&mSms, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.SMS{}, constants.ErrSmsNotFound
		}
		return domain.SMS{}, err
	}

	return mSms.ToDomain().(domain.SMS), nil
}

// ClaimForDelivery guarantees that only one worker may call the external
// provider for a pending/retry SMS. Duplicate queued tasks fail the claim.
func (s smsRepository) ClaimForDelivery(ctx context.Context, id uint) (bool, error) {
	result := s.db.WithContext(ctx).Model(&model.SMS{}).
		Where("id = ? AND status IN ?", id, []string{
			domain.NotificationStatusPending.String(),
			domain.NotificationStatusRetry.String(),
		}).
		Update("status", domain.NotificationStatusProcessing.String())
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (s smsRepository) MarkSent(ctx context.Context, id uint) error {
	return s.transitionFromProcessing(ctx, id, domain.NotificationStatusSent)
}

func (s smsRepository) MarkRetry(ctx context.Context, id uint) error {
	return s.transitionFromProcessing(ctx, id, domain.NotificationStatusRetry)
}

func (s smsRepository) transitionFromProcessing(ctx context.Context, id uint, status domain.NotificationStatus) error {
	result := s.db.WithContext(ctx).Model(&model.SMS{}).
		Where("id = ? AND status = ?", id, domain.NotificationStatusProcessing.String()).
		Update("status", status.String())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return constants.ErrWrongStatus
	}
	return nil
}

func (s smsRepository) FailAndRefund(ctx context.Context, id, clientID, amount uint) error {
	return s.finalizeAndRefund(ctx, id, clientID, amount, domain.NotificationStatusFailed, []domain.NotificationStatus{
		domain.NotificationStatusPending,
		domain.NotificationStatusRetry,
		domain.NotificationStatusProcessing,
	})
}

func (s smsRepository) ExpireAndRefund(ctx context.Context, id, clientID, amount uint) error {
	return s.finalizeAndRefund(ctx, id, clientID, amount, domain.NotificationStatusExpired, []domain.NotificationStatus{
		domain.NotificationStatusPending,
		domain.NotificationStatusRetry,
	})
}

func (s smsRepository) finalizeAndRefund(
	ctx context.Context,
	id, clientID, amount uint,
	finalStatus domain.NotificationStatus,
	allowedStatuses []domain.NotificationStatus,
) error {
	allowed := make([]string, 0, len(allowedStatuses))
	for _, status := range allowedStatuses {
		allowed = append(allowed, status.String())
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.SMS{}).
			Where("id = ? AND client_id = ? AND status IN ?", id, clientID, allowed).
			Update("status", finalStatus.String())
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return nil
		}

		return tx.Model(&model.Client{}).
			Where("id = ?", clientID).
			Update("balance", gorm.Expr("balance + ?", amount)).Error
	})
}

func (s smsRepository) CountSince(ctx context.Context, since time.Time) (int, error) {
	var count int64

	err := s.db.WithContext(ctx).
		Model(&model.SMS{}).
		Where("updated_at >= ?", since).
		Where("status = ?", constants.SMS_STATUS_SENT).
		Count(&count).
		Error

	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func (s smsRepository) WithDB(db *gorm.DB) SmsRepository {
	return smsRepository{
		CommonBehaviourRepository: NewCommonBehaviour[model.SMS, domain.SMS](db),
		db:                        db,
	}
}
