package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

type QuoteResponse struct {
	Content string `json:"content"`
	Author  string `json:"author"`
}

var quoteHTTPClient = &http.Client{
	Timeout: 3 * time.Second,
}

func fetchQuote(ctx context.Context) (QuoteResponse, error) {
	url := "https://zenquotes.io/api/random"

	var lastErr error

	for i := 0; i < 3; i++ {
		// stop if request canceled
		select {
		case <-ctx.Done():
			return QuoteResponse{}, ctx.Err()
		default:
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return QuoteResponse{}, fmt.Errorf("build request: %w", err)
		}

		resp, err := quoteHTTPClient.Do(req)
		if err != nil {
			lastErr = classifyNetworkError(err)
			backoff(i)
			continue
		}

		if resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("upstream server error: %d", resp.StatusCode)
			backoff(i)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return QuoteResponse{}, fmt.Errorf("unexpected status: %d", resp.StatusCode)
		}

		var upstream []struct {
			Q string `json:"q"`
			A string `json:"a"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&upstream); err != nil {
			resp.Body.Close()
			return QuoteResponse{}, fmt.Errorf("decode error: %w", err)
		}
		resp.Body.Close()

		if len(upstream) == 0 {
			return QuoteResponse{}, fmt.Errorf("empty response")
		}

		return QuoteResponse{
			Content: upstream[0].Q,
			Author:  upstream[0].A,
		}, nil
	}

	return QuoteResponse{}, fmt.Errorf("all retries failed: %w", lastErr)
}

func backoff(attempt int) {
	delay := time.Duration(100*(1<<attempt)) * time.Millisecond
	time.Sleep(delay)
}

func classifyNetworkError(err error) error {
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return fmt.Errorf("timeout: %w", err)
		}
	}
	return fmt.Errorf("network error: %w", err)
}
