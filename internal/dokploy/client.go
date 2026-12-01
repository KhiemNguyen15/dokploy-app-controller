package dokploy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	composeID  string
	httpClient *http.Client
}

type Compose struct {
	Name          string `json:"name"`
	ComposeStatus string `json:"composeStatus"`
}

func New(baseURL, apiKey, composeID string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		apiKey:    apiKey,
		composeID: composeID,
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) Status(ctx context.Context) (Compose, error) {
	var compose Compose
	path := "/api/compose.one?composeId=" + url.QueryEscape(c.composeID)
	if err := c.request(ctx, http.MethodGet, path, nil, &compose); err != nil {
		return compose, err
	}
	if compose.ComposeStatus == "" {
		return compose, fmt.Errorf("Dokploy response did not include composeStatus")
	}
	return compose, nil
}

func (c *Client) Redeploy(ctx context.Context) error {
	return c.action(ctx, "compose.redeploy")
}

func (c *Client) Start(ctx context.Context) error {
	return c.action(ctx, "compose.start")
}

func (c *Client) Stop(ctx context.Context) error {
	return c.action(ctx, "compose.stop")
}

func (c *Client) action(ctx context.Context, endpoint string) error {
	body := struct {
		ComposeID string `json:"composeId"`
	}{ComposeID: c.composeID}
	return c.request(ctx, http.MethodPost, "/api/"+endpoint, body, nil)
}

func (c *Client) request(ctx context.Context, method, path string, body, result any) error {
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		requestBody = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, requestBody)
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Dokploy API returned HTTP %d", resp.StatusCode)
	}
	if result == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(result); err != nil {
		return fmt.Errorf("decode Dokploy response: %w", err)
	}
	return nil
}
