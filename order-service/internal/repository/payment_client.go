package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

type PaymentClient struct {
	baseURL string
	client  *http.Client
}

func NewPaymentClient(baseURL string) *PaymentClient {
	return &PaymentClient{
		baseURL: baseURL,
		client: &http.Client{Timeout: 2 * time.Second},
	}
}

type createPaymentRequest struct {
	OrderID     int64 `json:"order_id"`
	AmountCents int64 `json:"amount_cents"`
}

type createPaymentResponse struct {
	Status string `json:"status"`
}

var ErrPaymentTimeout = errors.New("payment timeout")

func (c *PaymentClient) CreatePayment(ctx context.Context, orderID int64, amountCents int64) (string, error) {
	body, err := json.Marshal(createPaymentRequest{OrderID: orderID, AmountCents: amountCents})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/payments", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return "", ErrPaymentTimeout
		}
		return "", err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", errors.New(string(b))
	}

	var out createPaymentResponse
	if err := json.Unmarshal(b, &out); err != nil {
		return "", err
	}
	return out.Status, nil
}
