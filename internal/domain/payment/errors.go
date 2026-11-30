package payment

import "errors"

var ErrPaymentCannotBeProcessed = errors.New("payment cannot be processed")
var ErrPaymentCannotBeCompleted = errors.New("payment cannot be completed")
var ErrPaymentCannotBeCancelled = errors.New("payment cannot be cancelled")
var ErrPaymentCannotBeFailed = errors.New("payment cannot be failed")

var ErrInvalidPaymentAmount = errors.New("invalid payment amount")
var ErrInvalidPaymentID = errors.New("invalid payment id")
var ErrInvalidPaymentUserID = errors.New("invalid payment user_id")
var ErrInvalidPaymentStatus = errors.New("invalid payment status")

var ErrUnsupportedCurrency = errors.New("unsupported currency")
