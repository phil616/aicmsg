package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	APIKey, Endpoint, Model string
	Timeout                 time.Duration
}
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type requestBody struct {
	Model     string    `json:"model"`
	System    string    `json:"system,omitempty"`
	Messages  []Message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
	Stream    bool      `json:"stream"`
}
type responseBody struct {
	Type    string `json:"type"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Error      *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// MessagesURL accepts a host, a versioned base URL, or a complete Messages endpoint.
func MessagesURL(endpoint string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("AICMSG_ENDPOINT must be an HTTP(S) URL without credentials, query or fragment")
	}
	p := strings.TrimRight(u.Path, "/")
	if strings.Contains(p, "/chat/completions") {
		return "", fmt.Errorf("OpenAI endpoint is unsupported; configure an Anthropic Messages endpoint")
	}
	switch {
	case strings.HasSuffix(p, "/v1/messages"):
	case strings.HasSuffix(p, "/v1"):
		p += "/messages"
	default:
		p += "/v1/messages"
	}
	u.Path = p
	return u.String(), nil
}
func (c *Client) Complete(messages []Message, maxTokens int) (string, error) {
	return c.CompleteContext(context.Background(), messages, maxTokens)
}
func (c *Client) CompleteContext(ctx context.Context, messages []Message, maxTokens int) (string, error) {
	endpoint, err := MessagesURL(c.Endpoint)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(c.APIKey) == "" || strings.TrimSpace(c.Model) == "" || maxTokens <= 0 || c.Timeout <= 0 {
		return "", fmt.Errorf("API key, model, positive max_tokens and timeout are required")
	}
	payload := requestBody{Model: c.Model, MaxTokens: maxTokens}
	for _, m := range messages {
		switch m.Role {
		case "system":
			if payload.System != "" {
				payload.System += "\n\n"
			}
			payload.System += m.Content
		case "user", "assistant":
			payload.Messages = append(payload.Messages, m)
		default:
			return "", fmt.Errorf("unsupported message role %q", m.Role)
		}
	}
	if len(payload.Messages) == 0 || payload.Messages[0].Role != "user" {
		return "", fmt.Errorf("Messages must start with a user message")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: c.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		content, retry, delay, err := c.completeOnce(ctx, client, endpoint, body)
		if err == nil {
			return content, nil
		}
		lastErr = fmt.Errorf("Anthropic attempt %d/3: %w", attempt+1, err)
		if !retry || attempt == 2 {
			break
		}
		if delay == 0 {
			delay = time.Duration(1<<attempt) * time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}
	}
	return "", lastErr
}
func (c *Client) completeOnce(ctx context.Context, client *http.Client, endpoint string, body []byte) (string, bool, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", false, 0, err
	}
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", ctx.Err() == nil, 0, fmt.Errorf("request failed (timeout %s): %w", c.Timeout, err)
	}
	defer resp.Body.Close()
	const limit = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", true, 0, fmt.Errorf("read response: %w", err)
	}
	if len(raw) > limit {
		return "", false, 0, fmt.Errorf("API response exceeds 4 MiB")
	}
	meta := fmt.Sprintf("HTTP %d, request-id=%s", resp.StatusCode, resp.Header.Get("request-id"))
	var decoded responseBody
	decodeErr := json.Unmarshal(raw, &decoded)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || decoded.Error != nil {
		detail := "non-JSON or unexpected API error response"
		if decoded.Error != nil {
			detail = decoded.Error.Type + ": " + decoded.Error.Message
		}
		detail = strings.ReplaceAll(detail, c.APIKey, "[REDACTED]")
		retry := resp.StatusCode == 408 || resp.StatusCode == 409 || resp.StatusCode == 429 || resp.StatusCode >= 500
		return "", retry, retryDelay(resp.Header.Get("Retry-After")), fmt.Errorf("%s: %s", meta, detail)
	}
	if decodeErr != nil {
		return "", false, 0, fmt.Errorf("%s: invalid JSON: %w", meta, decodeErr)
	}
	if decoded.Type != "message" {
		return "", false, 0, fmt.Errorf("%s: expected Anthropic message response", meta)
	}
	if decoded.StopReason != "end_turn" && decoded.StopReason != "stop_sequence" {
		return "", false, 0, fmt.Errorf("%s: incomplete/unsupported stop_reason %q; for max_tokens increase AICMSG_MAX_TOKENS", meta, decoded.StopReason)
	}
	var parts []string
	for _, block := range decoded.Content {
		if block.Type == "text" {
			parts = append(parts, block.Text)
		}
	}
	content := strings.TrimSpace(strings.Join(parts, "\n"))
	if content == "" || strings.ContainsRune(content, 0) {
		return "", false, 0, fmt.Errorf("%s: empty or invalid message text", meta)
	}
	return content, false, 0, nil
}
func retryDelay(value string) time.Duration {
	var delay time.Duration
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		if seconds > 60 {
			seconds = 60
		}
		delay = time.Duration(seconds) * time.Second
	} else if date, err := http.ParseTime(value); err == nil {
		delay = time.Until(date)
	}
	if delay < 0 {
		return 0
	}
	if delay > 60*time.Second {
		return 60 * time.Second
	}
	return delay
}
