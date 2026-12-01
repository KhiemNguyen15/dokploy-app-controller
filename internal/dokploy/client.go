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
	baseURL       string
	apiKey        string
	applicationID string
	httpClient    *http.Client
}

type Application struct {
	Name              string `json:"name"`
	ApplicationStatus string `json:"applicationStatus"`
}

func New(baseURL, apiKey, applicationID string) *Client {
	return &Client{
		baseURL:       strings.TrimRight(baseURL, "/"),
		apiKey:        apiKey,
		applicationID: applicationID,
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) Status(ctx context.Context) (Application, error) {
	var app Application
	path := "/api/application.one?applicationId=" + url.QueryEscape(c.applicationID)
	if err := c.request(ctx, http.MethodGet, path, nil, &app); err != nil {
		return app, err
	}
	if app.ApplicationStatus == "" {
		return app, fmt.Errorf("Dokploy response did not include applicationStatus")
	}
	return app, nil
}

func (c *Client) Redeploy(ctx context.Context) error {
	return c.action(ctx, "application.redeploy")
}

func (c *Client) Start(ctx context.Context) error {
	return c.action(ctx, "application.start")
}

func (c *Client) Stop(ctx context.Context) error {
	return c.action(ctx, "application.stop")
}

func (c *Client) action(ctx context.Context, endpoint string) error {
	body := struct {
		ApplicationID string `json:"applicationId"`
	}{ApplicationID: c.applicationID}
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
