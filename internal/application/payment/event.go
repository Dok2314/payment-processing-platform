package payment

import (
	"context"
	"errors"
)

const (
	EventTypePaymentStatusChanged = "PaymentStatusChanged"
)

var ErrEventNotFound = errors.New("event not found")

type OutboxEvent struct {
	ID        string
	PaymentID string
	EventType string
	Payload   []byte
}

type OutboxRepository interface {
	GetPendingEvents(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkEventProcessed(ctx context.Context, eventID string) error
}
