package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const defaultTimeout = 60 * time.Second

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: timeout},
	}
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type embedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
}

type legacyEmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type legacyEmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

var errEndpointNotFound = errors.New("ollama: embedding endpoint not found")

func (c *Client) Embed(ctx context.Context, model string, inputs []string) ([][]float32, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	if model == "" {
		return nil, errors.New("ollama: embedding model is required")
	}

	embs, err := c.embedModern(ctx, model, inputs)
	if err == nil {
		return embs, nil
	}
	if !errors.Is(err, errEndpointNotFound) {
		return nil, err
	}

	return c.embedLegacy(ctx, model, inputs)
}

func (c *Client) embedModern(ctx context.Context, model string, inputs []string) ([][]float32, error) {
	embs, err := c.postModern(ctx, model, inputs)
	if err != nil {
		return nil, err
	}
	if len(embs) != len(inputs) {
		return nil, fmt.Errorf("ollama /api/embed: got %d embeddings for %d inputs", len(embs), len(inputs))
	}

	return embs, nil
}

func (c *Client) postModern(ctx context.Context, model string, inputs []string) ([][]float32, error) {
	body, err := json.Marshal(embedRequest{Model: model, Input: inputs})
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			if err := sleepCtx(ctx, backoff(attempt)); err != nil {
				return nil, err
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/embed", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := c.httpClient.Do(req)
		if err == nil {
			data, readErr := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
			resp.Body.Close()
			if readErr != nil {
				err = fmt.Errorf("ollama /api/embed: read response: %w", readErr)
			} else if resp.StatusCode == http.StatusNotFound {
				return nil, errEndpointNotFound
			} else if resp.StatusCode/100 != 2 {
				err = newHTTPError("POST /api/embed", resp.StatusCode, data)
			} else {
				var out embedResponse
				if unmarshalErr := json.Unmarshal(data, &out); unmarshalErr != nil {
					err = fmt.Errorf("ollama /api/embed: decode response: %w", unmarshalErr)
				} else {
					return out.Embeddings, nil
				}
			}
		}

		lastErr = err
		if !retryable(ctx, err) {
			break
		}
	}

	return nil, lastErr
}

func (c *Client) embedLegacy(ctx context.Context, model string, inputs []string) ([][]float32, error) {
	out := make([][]float32, len(inputs))
	for i, input := range inputs {
		vec, err := c.postLegacy(ctx, model, input)
		if err != nil {
			return nil, fmt.Errorf("ollama embeddings[%d]: %w", i, err)
		}
		if len(vec) == 0 {
			return nil, fmt.Errorf("ollama embeddings[%d]: empty embedding", i)
		}
		out[i] = vec
	}

	return out, nil
}

func (c *Client) postLegacy(ctx context.Context, model, prompt string) ([]float32, error) {
	body, err := json.Marshal(legacyEmbedRequest{Model: model, Prompt: prompt})
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			if err := sleepCtx(ctx, backoff(attempt)); err != nil {
				return nil, err
			}
		}

		vec, err := c.doLegacy(ctx, body)
		if err == nil {
			return vec, nil
		}
		lastErr = err
		if !retryable(ctx, err) {
			break
		}
	}

	return nil, lastErr
}

func (c *Client) doLegacy(ctx context.Context, body []byte) ([]float32, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, fmt.Errorf("ollama /api/embeddings: read response: %w", err)
	}
	if resp.StatusCode/100 != 2 {
		return nil, newHTTPError("POST /api/embeddings", resp.StatusCode, data)
	}

	var out legacyEmbedResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("ollama /api/embeddings: decode response: %w", err)
	}

	return out.Embedding, nil
}

type ChatOptions struct {
	NumPredict int `json:"num_predict,omitempty"`
}

const defaultKeepAlive = "30m"

type chatRequest struct {
	Model     string        `json:"model"`
	Messages  []ChatMessage `json:"messages"`
	Stream    bool          `json:"stream"`
	Options   *ChatOptions  `json:"options,omitempty"`
	KeepAlive string        `json:"keep_alive,omitempty"`
}

type chatResponse struct {
	Message ChatMessage `json:"message"`
}

func (c *Client) Chat(ctx context.Context, model string, messages []ChatMessage) (string, error) {
	return c.ChatWithOptions(ctx, model, messages, ChatOptions{})
}

func (c *Client) ChatWithOptions(ctx context.Context, model string, messages []ChatMessage, options ChatOptions) (string, error) {
	if model == "" {
		return "", errors.New("ollama: chat model is required")
	}

	request := chatRequest{
		Model:     model,
		Messages:  messages,
		Stream:    false,
		KeepAlive: defaultKeepAlive,
	}
	if options.NumPredict > 0 {
		request.Options = &options
	}

	body, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode/100 != 2 {
		return "", newHTTPError("POST /api/chat", resp.StatusCode, data)
	}

	var out chatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("ollama /api/chat: decode response: %w", err)
	}

	content := strings.TrimSpace(out.Message.Content)
	if content == "" {
		return "", errors.New("ollama /api/chat: empty response")
	}

	return content, nil
}

type httpError struct {
	Method     string
	StatusCode int
	Body       string
}

func newHTTPError(method string, status int, body []byte) error {
	msg := strings.TrimSpace(string(body))
	if (method == "POST /api/embed" || method == "POST /api/embeddings") && (status == http.StatusNotFound || status == http.StatusBadRequest) {
		lower := strings.ToLower(msg)
		if strings.Contains(lower, "not support") && strings.Contains(lower, "embed") {
			return fmt.Errorf("model does not support embeddings; pull a dedicated embedding model (e.g. `ollama pull nomic-embed-text`) and set EMBEDDING_MODEL / OLLAMA_EMBEDDING_MODEL — %s", msg)
		}
	}

	return &httpError{Method: method, StatusCode: status, Body: msg}
}

func (e *httpError) Error() string {
	return fmt.Sprintf("%s: status %d: %s", e.Method, e.StatusCode, e.Body)
}

func retryable(ctx context.Context, err error) bool {
	if ctx.Err() != nil || errors.Is(err, errEndpointNotFound) {
		return false
	}

	var statusErr *httpError
	if errors.As(err, &statusErr) {
		return statusErr.StatusCode >= 500
	}

	var networkErr net.Error
	return errors.As(err, &networkErr)
}

func backoff(attempt int) time.Duration {
	return 100 * time.Millisecond * time.Duration(1<<uint(attempt))
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
