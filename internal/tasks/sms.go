package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"notification/internal/constants"
	"notification/internal/dto"
	"time"

	log "notification/pkg/logger"

	"github.com/hibiken/asynq"
)

type Priority string

const (
	LowPriority     Priority = "low"
	DefaultPriority Priority = "default"
	HighPriority    Priority = "high"
)

type QueueType string

const (
	ExpressQueue QueueType = "express"
	NormalQueue  QueueType = "normal"
)

func NewTask(msg dto.Message, queue QueueType, maxRetry int, timeoutInSec time.Duration) (*asynq.Task, error) {
	message, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(string(queue)+":task", message, asynq.MaxRetry(maxRetry), asynq.Timeout(timeoutInSec)), nil
}

type Bus struct {
	client       *asynq.Client
	maxRetry     int
	timeoutInSec time.Duration
}

func NewBus(c *asynq.Client, maxRetry int, timoutInSec time.Duration) *Bus {
	return &Bus{
		client:       c,
		maxRetry:     maxRetry,
		timeoutInSec: timoutInSec,
	}
}

func (q *Bus) Enqueue(msg dto.Message, queue QueueType, priority Priority) error {
	t, err := NewTask(msg, queue, q.maxRetry, q.timeoutInSec)
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}
	var targetQueue string

	// 1. Map your application parameters to underlying Asynq queue structures
	if queue == ExpressQueue {
		// Express worker processes EVERYTHING out of the "default" asynq queue
		targetQueue = "default"
	} else {
		// Normal worker respects actual weight priority variants
		switch priority {
		case HighPriority:
			targetQueue = "high"
		case LowPriority:
			targetQueue = "low"
		default:
			targetQueue = "low" // default fallback for normal tier
		}
	}
	_, err = q.client.Enqueue(t, asynq.Queue(targetQueue))
	if err != nil {
		return fmt.Errorf("asynq enqueue failed: %w", err)
	}

	return nil
}

type Consumer interface {
	Consume(ctx context.Context, msg dto.Message, retry, maxRetry int) error
}

type Worker struct {
	server   *asynq.Server
	consumer Consumer
	logger   log.Logger
}

func NewWorker(s *asynq.Server, c Consumer, logger log.Logger) *Worker {
	return &Worker{
		server:   s,
		consumer: c,
		logger:   logger,
	}
}

func (w *Worker) StartWorker(prefix string) error {
	mux := asynq.NewServeMux()
	mux.HandleFunc(prefix+":task", w.HandleTask)
	return w.server.Run(mux)
}

func (w *Worker) HandleTask(ctx context.Context, t *asynq.Task) error {
	// Returning an error asks Asynq to retry this task. Consume protects terminal
	// database transitions and refunds from duplicate execution, but provider-side
	// delivery requires an idempotency key based on dto.Message.Id for full
	// exactly-once behavior. See sms_consumer.Consumer.Consume.
	retry, _ := asynq.GetRetryCount(ctx)
	maxRetry, _ := asynq.GetMaxRetry(ctx)

	var p dto.Message
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("unmarshalling json: %w", err)
	}
	if err := w.consumer.Consume(ctx, p, retry, maxRetry); err != nil {
		if errors.Is(err, constants.ErrExpiryReached) ||
			errors.Is(err, constants.ErrWrongStatus) ||
			errors.Is(err, constants.ErrBackOffRetry) {
			return nil
		}
		w.logger.Error("failed send notification", log.J{
			"providerName": p.ProviderName,
			"error":        err.Error(),
			"payload":      p,
		})
		return fmt.Errorf("notification task failed: %w", err)
	}

	return nil
}
