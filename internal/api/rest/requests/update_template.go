package requests

type UpdateTemplate struct {
	ID         uint   `json:"id"`
	Code       string `json:"code" validate:"required"`
	Content    string `json:"content" validate:"required"`
	Params     string `json:"params" validate:"required"`
	ProviderID uint   `json:"provider_id" validate:"required,number"`
	Priority   string `json:"priority" validate:"required"`
	Type       string `json:"type" validate:"required"`
}

func (u *UpdateTemplate) PrepareForValidation() {}
