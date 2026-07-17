package template

import (
	"context"
	"fmt"
	"notification/internal/api/rest/requests"
	"notification/internal/constants"
	"notification/internal/domain"
	"notification/internal/dto"
	"notification/internal/tasks"
	"strings"
	"time"

	log "notification/pkg/logger"
)

func (s Service) SendTemplate(ctx context.Context, req requests.SendWithTemplateRequest, client domain.Client) error {

	//err := s.ClientRepository.UpdateBalance(ctx, constants.SmsPrice, client.ID)
	//if err != nil {
	//	return err
	//}
	tmpl, err := s.TemplateRepository.FindByCode(ctx, req.TemplateCode)
	if err != nil {
		return err
	}

	p, err := s.providerRepository.ByID(ctx, tmpl.ActiveProviderID)
	if err != nil {
		return err
	}

	if !p.Active {
		s.logger.Info("provider is not active", log.J{
			"name": p.Name,
			"id":   p.ID,
		})
		return constants.ErrProviderIsNotActive
	}

	return s.SendWithRowTemplate(ctx, client, req, tmpl, &p)
}

func (s Service) SendWithRowTemplate(ctx context.Context, client domain.Client, req requests.SendWithTemplateRequest, tmpl domain.Template, provider *domain.Provider) error {
	content := s.createContent(tmpl.Content, req.Params)

	params := make([]string, 0)
	if len(tmpl.Params) != 0 {
		templateParams := strings.Split(tmpl.Params, ",")
		for _, k := range templateParams {
			if _, ok := req.Params[k]; !ok {
				return constants.ErrTemplateParamsIsRequired
			}
			params = append(params, req.Params[k])
		}
	}

	var exp time.Time
	if req.ExpiredAt != "" {
		exp, _ = time.Parse(time.RFC3339, req.ExpiredAt)
	} else {
		exp = time.Now()
	}

	if tmpl.Type == constants.SMS_TYPE_SMS {
		exp = exp.Add(s.messagesTTL.SMS)
	} else {
		exp = exp.Add(s.messagesTTL.OTP)
	}

	sms := domain.SMS{
		ProviderId: tmpl.ActiveProviderID,
		TemplateID: tmpl.ID,
		Client:     client,
		Mobile:     req.Mobile,
		Content:    content,
		Status:     domain.NotificationStatusPending,
		ExpiredAt:  exp,
	}

	sms, err := s.SmsRepository.Accept(ctx, sms, constants.SmsPrice)
	if err != nil {
		return err
	}

	t := dto.Message{
		Id:           sms.ID,
		ProviderID:   provider.ID,
		ProviderName: provider.Name,
		SmsType:      string(tmpl.Type),
		Type:         dto.TemplateTypeRow,
		Params:       params,
	}

	priority := tasks.LowPriority
	queueType := tasks.NormalQueue

	if client.IsExpress {
		priority = tasks.DefaultPriority
		queueType = tasks.ExpressQueue
	}
	if client.IsVip {
		priority = tasks.HighPriority
	}
	if err := s.bus.Enqueue(t, queueType, priority); err != nil {
		if refundErr := s.SmsRepository.FailAndRefund(ctx, sms.ID, client.ID, constants.SmsPrice); refundErr != nil {
			return fmt.Errorf("enqueue sms: %v; fail and refund: %w", err, refundErr)
		}
		return err
	}

	return nil

}

func (s Service) createContent(content string, params map[string]string) string {
	for key, value := range params {
		placeholder := fmt.Sprintf("{%s}", key)
		content = strings.ReplaceAll(content, placeholder, value)
	}

	return content
}
