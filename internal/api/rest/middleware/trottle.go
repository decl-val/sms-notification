package middleware

import (
	"context"
	"net/http"
	"notification/internal/config"
	"notification/internal/derrors"
	"notification/internal/domain"
	"time"

	response_formatter "notification/pkg/response_formatter"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type ThrottleMiddleware struct {
	smsService                    smsServiceInterface
	responseFormatter             response_formatter.ResponseFormatter
	rateLimitCount                int
	reservedExpressRateLimitCount int
}

type smsServiceInterface interface {
	CountSince(ctx context.Context, duration time.Time) (int, error)
}

type Data struct {
	Mobile string `json:"mobile"`
}

func NewThrottleMiddleware(
	us smsServiceInterface,
	cfg config.Throttle,
	responseFormatter response_formatter.ResponseFormatter,
) ThrottleMiddleware {
	return ThrottleMiddleware{
		smsService:                    us,
		rateLimitCount:                cfg.Count,
		reservedExpressRateLimitCount: cfg.Reserved,
		responseFormatter:             responseFormatter,
	}
}

func (t *ThrottleMiddleware) Throttle(c *gin.Context) {
	var data Data

	rawClient, exists := c.Get("client")
	if !exists {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	client := rawClient.(domain.Client)
	err := c.ShouldBindBodyWith(&data, binding.JSON)
	if err != nil {
		_ = c.Error(err)
		t.responseFormatter.Error(c, derrors.ErrValidation)
		return
	}

	actualCount, err := t.smsService.CountSince(c, time.Now().Add(-1*time.Minute))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	limitCount := t.rateLimitCount

	if !client.IsExpress {
		limitCount -= t.reservedExpressRateLimitCount
	}

	if actualCount >= limitCount {
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
		return
	}

	c.Next()
}
