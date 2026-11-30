package payment

import (
	"errors"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func recordSpanError(span trace.Span, err error) {
	if err == nil || errors.Is(err, ErrPaymentNotFound) {
		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
}
