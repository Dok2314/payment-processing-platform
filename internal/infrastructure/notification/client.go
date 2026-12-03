package notification

import (
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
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
