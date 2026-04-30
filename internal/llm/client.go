package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	APIKey   string
	Endpoint string
	Model    string
	Timeout  time.Duration
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type requestBody struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
}

type responseBody struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (c *Client) Complete(messages []Message, maxTokens int) (string, error) {
	body, err := json.Marshal(requestBody{
		Model:       c.Model,
		Messages:    messages,
		MaxTokens:   maxTokens,
		Temperature: 0.3,
		Stream:      false,
	})
	if err != nil {
		return "", err
	}

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		content, retry, err := c.completeOnce(body)
		if err == nil {
			return strings.TrimSpace(content), nil
		}
		lastErr = err
		if !retry || attempt == 2 {
			break
		}
		time.Sleep(time.Duration(1<<attempt) * time.Second)
	}
	return "", lastErr
}

func (c *Client) completeOnce(body []byte) (string, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	url := strings.TrimRight(c.Endpoint, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", false, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", false, fmt.Errorf("request timed out; check network connectivity or AICMSG_ENDPOINT")
		}
		return "", false, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false, err
	}

	var decoded responseBody
	_ = json.Unmarshal(raw, &decoded)
	if resp.StatusCode >= 500 {
		return "", true, fmt.Errorf("API server error %d: %s", resp.StatusCode, apiErrorMessage(decoded, raw))
	}
	if resp.StatusCode >= 400 {
		return "", false, fmt.Errorf("API request error %d: %s", resp.StatusCode, apiErrorMessage(decoded, raw))
	}
	if len(decoded.Choices) == 0 {
		return "", false, fmt.Errorf("API response contained no choices: %s", strings.TrimSpace(string(raw)))
	}

	return decoded.Choices[0].Message.Content, false, nil
}

func apiErrorMessage(decoded responseBody, raw []byte) string {
	if decoded.Error != nil && decoded.Error.Message != "" {
		return decoded.Error.Message
	}
	return strings.TrimSpace(string(raw))
}
