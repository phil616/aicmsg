package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMessagesProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Method != "POST" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "secret" || r.Header.Get("anthropic-version") != "2023-06-01" || r.Header.Get("Authorization") != "" {
			t.Error("incorrect headers")
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if string(body["system"]) != `"instructions"` || string(body["max_tokens"]) != "1024" {
			t.Errorf("incorrect body %s", body)
		}
		if strings.Contains(string(body["messages"]), `"system"`) {
			t.Error("system role leaked into messages")
		}
		w.Write([]byte(`{"type":"message","content":[{"type":"thinking","thinking":"private"},{"type":"text","text":"fix: 中文"},{"type":"text","text":"body"}],"stop_reason":"end_turn"}`))
	}))
	defer server.Close()
	c := Client{APIKey: "secret", Endpoint: server.URL, Model: "test", Timeout: time.Second}
	got, err := c.Complete([]Message{{"system", "instructions"}, {"user", "diff"}}, 1024)
	if err != nil || got != "fix: 中文\nbody" {
		t.Fatalf("%q %v", got, err)
	}
}
func TestMessagesURL(t *testing.T) {
	for _, base := range []string{"https://example.com", "https://example.com/", "https://example.com/v1/", "https://example.com/v1/messages/"} {
		got, err := MessagesURL(base)
		if err != nil || got != "https://example.com/v1/messages" {
			t.Errorf("%s: %s %v", base, got, err)
		}
	}
	for _, base := range []string{"", ":bad", "ftp://host", "https://user:pass@host", "https://host?key=secret", "https://host/v1/chat/completions"} {
		if _, err := MessagesURL(base); err == nil {
			t.Errorf("accepted %s", base)
		}
	}
}
func TestBadResponses(t *testing.T) {
	cases := []struct {
		name, body, want string
		status           int
	}{
		{"auth", `{"type":"error","error":{"type":"authentication_error","message":"bad secret"}}`, "authentication_error", 401},
		{"html", "<html>bad gateway</html>", "invalid JSON", 200},
		{"empty", `{"type":"message","content":[],"stop_reason":"end_turn"}`, "empty", 200},
		{"truncated", `{"type":"message","content":[{"type":"text","text":"fix"}],"stop_reason":"max_tokens"}`, "max_tokens", 200},
		{"openai", `{"choices":[]}`, "expected Anthropic", 200},
		{"redirect", "", "HTTP 302", 302},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("request-id", "req-test")
				w.Header().Set("Location", "http://example.com")
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer server.Close()
			c := Client{"secret", server.URL, "test", time.Second}
			_, err := c.Complete([]Message{{"user", "diff"}}, 10)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "req-test") || strings.Contains(err.Error(), "bad secret") || calls != 1 {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}
func TestRetryAndCancellation(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(429)
			w.Write([]byte(`{"error":{"type":"rate_limit_error","message":"slow down"}}`))
			return
		}
		w.Write([]byte(`{"type":"message","content":[{"type":"text","text":"fix: retry"}],"stop_reason":"end_turn"}`))
	}))
	defer server.Close()
	c := Client{"secret", server.URL, "test", time.Second}
	if _, err := c.Complete([]Message{{"user", "diff"}}, 10); err != nil || calls != 2 {
		t.Fatalf("calls=%d %v", calls, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.CompleteContext(ctx, []Message{{"user", "diff"}}, 10); err == nil {
		t.Fatal("expected cancellation")
	}
}
func TestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(100 * time.Millisecond) }))
	defer server.Close()
	c := Client{"secret", server.URL, "test", 10 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.CompleteContext(ctx, []Message{{"user", "diff"}}, 10); err == nil {
		t.Fatal("expected timeout")
	}
}
