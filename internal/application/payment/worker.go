package payment

import (
	"context"
	"encoding/json"
	"fmt"
	domainpayment "payment-processing-platform/internal/domain/payment"
)

type NotificationSender interface {
	NotifyPaymentStatusChanged(
		ctx context.Context,
		paymentID string,
		userID string,
		status domainpayment.PaymentStatus,
	) error
}

type Worker struct {
	repo   OutboxRepository
	sender NotificationSender
}

type paymentStatusPayload struct {
	PaymentID string `json:"payment_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
}

func NewWorker(repo OutboxRepository, sender NotificationSender) *Worker {
	return &Worker{
		repo:   repo,
		sender: sender,
	}
}

func (w *Worker) ProcessPendingEvents(ctx context.Context) error {
	events, err := w.repo.GetPendingEvents(ctx, 10)
	if err != nil {
		return fmt.Errorf("get pending events: %w", err)
	}

	for _, event := range events {
		var payload paymentStatusPayload

		err := json.Unmarshal(event.Payload, &payload)
		if err != nil {
			return fmt.Errorf("unmarshal event payload: %w", err)
		}

		err = w.sender.NotifyPaymentStatusChanged(
			ctx,
			payload.PaymentID,
			payload.UserID,
			domainpayment.PaymentStatus(payload.Status),
		)
		if err != nil {
			return fmt.Errorf("send notification: %w", err)
		}

		err = w.repo.MarkEventProcessed(ctx, event.ID)
		if err != nil {
			return fmt.Errorf("mark event processed: %w", err)
		}
	}

	return nil
}
