package requests

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"notification/internal/constants"
)

const (
	maxTemplateCodeLength = 100
	maxParamsCount        = 20
	maxParamKeyLength     = 64
	maxParamValueLength   = 1024
)

var mobilePattern = regexp.MustCompile(`^(?:\+[1-9][0-9]{7,14}|0[0-9]{9,14})$`)

type SendWithTemplateRequest struct {
	Mobile       string            `json:"mobile" binding:"required"`
	TemplateCode string            `json:"template_code" binding:"required"`
	Params       map[string]string `json:"params"`
	ExpiredAt    string            `json:"expired_at"`
}

func (s SendWithTemplateRequest) Validate() error {
	if !mobilePattern.MatchString(s.Mobile) {
		return errors.New("mobile must be a valid local or E.164 phone number")
	}

	templateCode := strings.TrimSpace(s.TemplateCode)
	if templateCode == "" || len(templateCode) > maxTemplateCodeLength {
		return errors.New("template_code must be between 1 and 100 characters")
	}

	if len(s.Params) > maxParamsCount {
		return errors.New("params cannot contain more than 20 items")
	}
	for key, value := range s.Params {
		if strings.TrimSpace(key) == "" || len(key) > maxParamKeyLength {
			return errors.New("param keys must be between 1 and 64 characters")
		}
		if len(value) > maxParamValueLength {
			return errors.New("param values cannot exceed 1024 characters")
		}
	}

	if s.ExpiredAt != "" {
		expiredAt, err := time.Parse(time.RFC3339, s.ExpiredAt)
		if err != nil || !expiredAt.After(time.Now()) {
			return constants.ErrExpiryDateTime
		}
	}

	return nil
}
