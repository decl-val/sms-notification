package domain

import "time"

type SMS struct {
	ID         uint
	ProviderId uint
	TemplateID uint
	Mobile     string
	Content    string
	Status     NotificationStatus
	ExpiredAt  time.Time
	Client     Client
}

func (s SMS) IsDomain() bool {
	return true
}
