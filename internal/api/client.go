package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/authn-sh/cli/internal/version"
)

const defaultTimeout = 30 * time.Second

type Client struct {
	BaseURL    string
	SecretKey  string
	HTTPClient *http.Client
	UserAgent  string
}

func New(baseURL, secretKey string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		SecretKey:  secretKey,
		HTTPClient: &http.Client{Timeout: defaultTimeout},
		UserAgent:  fmt.Sprintf("authn-cli/%s", version.Version),
	}
}

type APIError struct {
	Status    int
	RequestID string
	Message   string
	Body      string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%d %s (request_id=%s)", e.Status, e.Message, e.RequestID)
	}
	return fmt.Sprintf("%d (request_id=%s): %s", e.Status, e.RequestID, e.Body)
}

func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	if c.SecretKey == "" {
		return errors.New("no secret key configured: run `authn config set secret-key sk_…`")
	}

	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.SecretKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		apiErr := &APIError{
			Status:    resp.StatusCode,
			RequestID: resp.Header.Get("X-Request-Id"),
			Body:      string(respBody),
		}
		var parsed struct {
			Errors []struct {
				Message     string `json:"message"`
				LongMessage string `json:"long_message"`
			} `json:"errors"`
		}
		if json.Unmarshal(respBody, &parsed) == nil && len(parsed.Errors) > 0 {
			if parsed.Errors[0].LongMessage != "" {
				apiErr.Message = parsed.Errors[0].LongMessage
			} else {
				apiErr.Message = parsed.Errors[0].Message
			}
		}
		return apiErr
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
