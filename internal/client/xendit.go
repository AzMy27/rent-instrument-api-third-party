package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"project-rental-alat-musik/internal/domain"
	"project-rental-alat-musik/internal/model"
	"time"
)

type xenditClient struct {
	secretKey  string
	httpClient *http.Client
}

func NewXenditClient() domain.PaymentClient {
	return &xenditClient{
		secretKey: os.Getenv("XENDIT_SECRET_KEY"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *xenditClient) CreateInvoice(ctx context.Context, externalID, email string, amount float64) (string, error) {
	payload := map[string]any{
		"external_id": externalID,
		"amount":      amount,
		"payer_email": email,
		"description": "Top up deposit Rental Alat Musik",
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.xendit.co/v2/invoices", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.secretKey, "")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("xendit error (%d): %s", resp.StatusCode, string(respBytes))
	}

	var result struct {
		InvoiceURL string `json:"invoice_url"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return "", err
	}
	return result.InvoiceURL, nil
}

func (c *xenditClient) GetInvoiceStatus(ctx context.Context, externalID string) (string, error) {
	endpoint := "https://api.xendit.co/v2/invoices?external_id=" + url.QueryEscape(externalID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.secretKey, "")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("xendit error (%d): %s", resp.StatusCode, string(respBytes))
	}

	var results []struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(respBytes, &results); err != nil {
		return "", err
	}
	if len(results) == 0 {
		return "", model.ErrNotFound
	}
	return results[0].Status, nil
}