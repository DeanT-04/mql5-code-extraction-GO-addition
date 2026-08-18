package vision

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// chatCompletionsPath is the OpenAI-compatible endpoint exposed by
// llama-server. It is the only endpoint this client talks to.
const chatCompletionsPath = "/v1/chat/completions"

// maxResponseBytes bounds the response body so a misbehaving server cannot
// exhaust memory; anything larger is rejected as an error rather than silently
// truncated.
const maxResponseBytes = 32 << 20 // 32 MiB

// Client transcribes images by talking to a local llama-server over HTTP. It
// implements Transcriber and is the only concrete Transcriber in the package;
// tests substitute a mock instead of ever contacting a real server.
type Client struct {
	baseURL string
	model   string
	timeout time.Duration
	http    *http.Client
}

// NewClient builds a Client from cfg. The returned client is ready to use.
func NewClient(cfg Config) *Client {
	return &Client{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		model:   cfg.Model,
		timeout: cfg.Timeout,
		http:    &http.Client{},
	}
}

// Transcribe sends image to the model server and returns the raw transcription
// text exactly as the model produced it (unmodified, for audit purposes).
func (c *Client) Transcribe(ctx context.Context, image []byte, mimeType string) (string, error) {
	if c.baseURL == "" {
		return "", errors.New("vision: no llama-server base URL configured")
	}

	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	body, err := c.buildRequest(image, mimeType)
	if err != nil {
		return "", err
	}

	endpoint, err := c.endpoint()
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("vision: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "", fmt.Errorf("vision: request timed out after %s: %w", c.timeout, context.DeadlineExceeded)
		}
		return "", fmt.Errorf("vision: request failed (is llama-server running at %s?): %w", c.baseURL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return "", fmt.Errorf("vision: read response: %w", err)
	}
	if len(respBody) > maxResponseBytes {
		return "", fmt.Errorf("vision: server response exceeds %d bytes", maxResponseBytes)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("vision: server returned HTTP %d: %s", resp.StatusCode, summarize(respBody))
	}

	text, err := parseContent(respBody)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(text) == "" {
		return "", ErrEmptyResponse
	}
	return text, nil
}

// endpoint joins the configured base URL with the chat-completions path,
// building the result from the parsed URL so a base URL carrying a path,
// query, or fragment cannot produce a malformed endpoint.
func (c *Client) endpoint() (string, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", fmt.Errorf("vision: invalid base URL %q: %w", c.baseURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("vision: base URL must be http or https, got %q", c.baseURL)
	}
	u.Path = strings.TrimRight(u.Path, "/") + chatCompletionsPath
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

// buildRequest encodes the OpenAI-compatible chat request. The image is sent
// as a base64 data URL; the original bytes are never re-encoded or resized.
func (c *Client) buildRequest(image []byte, mimeType string) ([]byte, error) {
	req := chatRequest{
		Model: c.model,
		Messages: []chatMessage{{
			Role: "user",
			Content: []chatContent{
				{Type: "text", Text: Prompt()},
				{Type: "image_url", ImageURL: &imageURL{
					URL: "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(image),
				}},
			},
		}},
		Temperature: 0, // deterministic transcription
		Stream:      false,
	}
	b, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("vision: encode request: %w", err)
	}
	return b, nil
}

// parseContent extracts the assistant text from a chat-completions response,
// accepting both the plain-string form and the array-of-parts form that some
// servers emit.
func parseContent(respBody []byte) (string, error) {
	var resp chatResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return "", fmt.Errorf("%w: %v", ErrMalformedResponse, err)
	}
	if resp.Error != nil {
		return "", fmt.Errorf("vision: server error: %s", resp.Error.Message)
	}
	if len(resp.Choices) == 0 {
		return "", ErrMalformedResponse
	}

	raw := resp.Choices[0].Message.Content
	if len(raw) == 0 {
		return "", ErrMalformedResponse
	}

	// Try the plain-string form first.
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}

	// Otherwise expect an array of parts and concatenate the text ones.
	var parts []chatContentPart
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", fmt.Errorf("%w: content is neither a string nor an array", ErrMalformedResponse)
	}
	var b strings.Builder
	for _, p := range parts {
		if p.Type == "text" || p.Type == "" {
			b.WriteString(p.Text)
		}
	}
	if b.Len() == 0 {
		return "", ErrMalformedResponse
	}
	return b.String(), nil
}

// summarize trims a non-200 response body to a short, safe diagnostic line.
func summarize(body []byte) string {
	s := strings.TrimSpace(string(body))
	if s == "" {
		return "(empty body)"
	}
	if len(s) > 300 {
		s = s[:300] + "..."
	}
	return s
}

// --- wire types ----------------------------------------------------------
// These mirror the llama-server (OpenAI-compatible) API but never leak beyond
// this package.

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

type chatMessage struct {
	Role    string        `json:"role"`
	Content []chatContent `json:"content"`
}

type chatContent struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type chatContentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
