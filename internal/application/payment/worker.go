package payment

import (
	"context"
	"encoding/json"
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
		return err
	}

	for _, event := range events {
		var payload paymentStatusPayload

		err := json.Unmarshal(event.Payload, &payload)
		if err != nil {
			return err
		}

		err = w.sender.NotifyPaymentStatusChanged(
			ctx,
			payload.PaymentID,
			payload.UserID,
			domainpayment.PaymentStatus(payload.Status),
		)
		if err != nil {
			return err
		}

		err = w.repo.MarkEventProcessed(ctx, event.ID)
		if err != nil {
			return err
		}
	}

	return nil
}
