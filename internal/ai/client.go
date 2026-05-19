package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

type LoggingRoundTripper struct {
	Proxied http.RoundTripper
	ApiKey  string
}

func (l *LoggingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", l.ApiKey))

	start := time.Now()
	resp, err := l.Proxied.RoundTrip(req)

	fmt.Printf("[HTTP] Request to %s took %v\n", req.URL.Path, time.Since(start))
	return resp, err
}

type AIClient struct {
	httpClient *http.Client
	model      string
	maxRetries int
	BaseURL    string // <--- ДОДАЛИ ПОЛЕ ДЛЯ ПІДМІНИ URL В ТЕСТАХ
}

func NewAIClient(apiKey string, model string) *AIClient {
	return &AIClient{
		model:      model,
		maxRetries: 3,
		BaseURL:    "https://api.openai.com/v1/chat/completions", // По дефолту реальний API
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
			Transport: &LoggingRoundTripper{
				Proxied: http.DefaultTransport,
				ApiKey:  apiKey,
			},
		},
	}
}

func (c *AIClient) AnalyzeCodeWithRetry(ctx context.Context, code string) (string, error) {
	if code == "" {
		return "", errors.New("empty code snippet")
	}

	reqBody := OpenAIRequest{
		Model: c.model,
		Messages: []Message{
			{Role: "system", Content: "Refactor this Go code for better memory efficiency."},
			{Role: "user", Content: code},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	baseWait := 10 * time.Millisecond // Для тестів зменшимо паузу, щоб не чекати секундами
	for attempt := 0; attempt < c.maxRetries; attempt++ {
		// Використовуємо c.BaseURL замість захардкодженного рядка
		req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL, bytes.NewBuffer(jsonData))
		if err != nil {
			return "", err
		}

		resp, err := c.httpClient.Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			var aiResp OpenAIResponse
			err = json.NewDecoder(resp.Body).Decode(&aiResp)
			resp.Body.Close()
			if err != nil {
				return "", err
			}
			return aiResp.Choices[0].Message.Content, nil
		}

		if resp != nil {
			resp.Body.Close()
		}

		waitDuration := baseWait * (1 << attempt)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(waitDuration):
			fmt.Printf("[Retry] Attempt %d failed, retrying in %v...\n", attempt+1, waitDuration)
		}
	}

	return "", errors.New("max retries reached, service unavailable")
}
