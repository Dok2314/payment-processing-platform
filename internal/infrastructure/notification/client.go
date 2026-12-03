package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	domainpayment "payment-processing-platform/internal/domain/payment"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type paymentStatusRequest struct {
	PaymentID string `json:"payment_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
}

func NewClient(baseURL string) *Client {
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: otelhttp.NewTransport(
			http.DefaultTransport,
		),
	}

	return &Client{
		baseURL:    baseURL,
		httpClient: client,
	}
}

func (c *Client) NotifyPaymentStatusChanged(
	ctx context.Context,
	paymentID string,
	userID string,
	status domainpayment.PaymentStatus,
) error {
	payload := paymentStatusRequest{
		PaymentID: paymentID,
		UserID:    userID,
		Status:    string(status),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal notification request: %w", err)
	}

	url := c.baseURL + "/notifications/payment-status"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("create notification request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send notification request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("notification service returned status: %s", resp.Status)
	}

	return nil
}
