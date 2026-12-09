package payment

import (
	"context"

	domainpayment "payment-processing-platform/internal/domain/payment"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type PaymentRepository interface {
	CreateIdempotent(
		ctx context.Context,
		key string,
		payment *domainpayment.Payment,
		payloadHash string,
	) (*domainpayment.Payment, error)
	Get(ctx context.Context, id string) (*domainpayment.Payment, error)
	UpdateWithOutbox(ctx context.Context, payment *domainpayment.Payment) error
}

type NotificationSender interface {
	NotifyPaymentStatusChanged(
		ctx context.Context,
		paymentID string,
		userID string,
		status domainpayment.PaymentStatus,
	) error
}

type PaymentService struct {
	repository PaymentRepository
	notifier   NotificationSender
}

func NewPaymentService(repository PaymentRepository, notifier NotificationSender) *PaymentService {
	return &PaymentService{
		repository: repository,
		notifier:   notifier,
	}
}

func (s *PaymentService) Create(
	ctx context.Context,
	key string,
	req PaymentRequest,
) (*domainpayment.Payment, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Create")
	defer span.End()

	id := uuid.NewString()

	span.SetAttributes(
		attribute.String("payment.user_id", req.UserID),
		attribute.String("payment.id", id),
	)

	currency, err := domainpayment.NewCurrency(req.Currency)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.currency", currency.Code()),
	)

	amount, err := domainpayment.ParseAmount(req.Amount, *currency)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.Int64("payment.amount_minor_units", amount),
	)

	money, err := domainpayment.NewMoney(amount, *currency)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	payment, err := domainpayment.NewPayment(id, req.UserID, *money)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	payloadHash, err := calculatePayloadHash(payment)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	payment, err = s.repository.CreateIdempotent(ctx, key, payment, payloadHash)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) Get(ctx context.Context, id string) (*domainpayment.Payment, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Get")
	defer span.End()

	span.SetAttributes(
		attribute.String("payment.id", id),
	)

	payment, err := s.repository.Get(ctx, id)

	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) Cancel(ctx context.Context, id string) (*domainpayment.Payment, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Cancel")
	defer span.End()

	span.SetAttributes(
		attribute.String("payment.id", id),
	)

	payment, err := s.repository.Get(ctx, id)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.status.before", string(payment.Status())),
	)

	err = payment.Cancel()
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.status.after", string(payment.Status())),
	)

	err = s.repository.UpdateWithOutbox(ctx, payment)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.AddEvent(
		"payment.status_persisted",
		trace.WithAttributes(
			attribute.String("payment.status", string(payment.Status())),
		),
	)

	err = s.notifier.NotifyPaymentStatusChanged(
		ctx,
		payment.ID(),
		payment.UserID(),
		payment.Status(),
	)

	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) Process(ctx context.Context, id string) (*domainpayment.Payment, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Process")
	defer span.End()

	span.SetAttributes(
		attribute.String("payment.id", id),
	)

	payment, err := s.repository.Get(ctx, id)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.status.before", string(payment.Status())),
	)

	err = payment.MoveToProcessing()
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.status.after", string(payment.Status())),
	)

	err = s.repository.UpdateWithOutbox(ctx, payment)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.AddEvent(
		"payment.status_persisted",
		trace.WithAttributes(
			attribute.String("payment.status", string(payment.Status())),
		),
	)

	err = s.notifier.NotifyPaymentStatusChanged(
		ctx,
		payment.ID(),
		payment.UserID(),
		payment.Status(),
	)

	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) Complete(ctx context.Context, id string) (*domainpayment.Payment, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Complete")
	defer span.End()

	span.SetAttributes(
		attribute.String("payment.id", id),
	)

	payment, err := s.repository.Get(ctx, id)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.status.before", string(payment.Status())),
	)

	err = payment.Complete()
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("payment.status.after", string(payment.Status())),
	)

	err = s.repository.UpdateWithOutbox(ctx, payment)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	span.AddEvent(
		"payment.status_persisted",
		trace.WithAttributes(
			attribute.String("payment.status", string(payment.Status())),
		),
	)

	err = s.notifier.NotifyPaymentStatusChanged(
		ctx,
		payment.ID(),
		payment.UserID(),
		payment.Status(),
	)

	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return payment, nil
}
