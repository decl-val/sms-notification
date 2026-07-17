package domain

import "time"

type TemplatePriority string
type TemplateType string

const (
	TemplateSMSType TemplateType = "SMS"
	TemplateOTPType TemplateType = "OTP"
)

type Template struct {
	ID               uint
	Code             string
	Content          string
	Params           string
	ActiveProviderID uint
	Type             TemplateType
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (t Template) IsDomain() bool {
	return true
}
