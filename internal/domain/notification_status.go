package domain

import "notification/internal/constants"

type NotificationStatus string

const (
	NotificationStatusPending    NotificationStatus = constants.SMS_STATUS_PENDING
	NotificationStatusProcessing NotificationStatus = "processing"
	NotificationStatusSent       NotificationStatus = constants.SMS_STATUS_SENT
	NotificationStatusRetry      NotificationStatus = "retry"
	NotificationStatusFailed     NotificationStatus = constants.SMS_STATUS_FAIL
	NotificationStatusExpired    NotificationStatus = "expired"
)

func (n NotificationStatus) String() string {
	return string(n)
}
