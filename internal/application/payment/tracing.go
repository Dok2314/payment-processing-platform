package payment

import (
	"errors"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func recordSpanError(span trace.Span, err error) {
	if err == nil ||
		errors.Is(err, ErrPaymentNotFound) ||
		errors.Is(err, ErrIdempotencyKeyReuse) ||
		errors.Is(err, ErrUnsupportedCurrency) ||
		errors.Is(err, ErrPaymentCannotBeProcessed) ||
		errors.Is(err, ErrPaymentCannotBeCompleted) ||
		errors.Is(err, ErrPaymentCannotBeCancelled) ||
		errors.Is(err, ErrPaymentCannotBeFailed) ||
		errors.Is(err, ErrInvalidPaymentAmount) ||
		errors.Is(err, ErrInvalidPaymentID) ||
		errors.Is(err, ErrInvalidPaymentUserID) ||
		errors.Is(err, ErrInvalidPaymentStatus) {
		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}
