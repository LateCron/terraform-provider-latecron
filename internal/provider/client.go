package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

const (
	maxRetries     = 3
	initialBackoff = 1 * time.Second
)

// Client is the HTTP client for the LateCron API.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	UserAgent  string
}

// NewClient creates a new LateCron API client.
func NewClient(baseURL, apiKey, version string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		UserAgent: fmt.Sprintf("terraform-provider-latecron/%s", version),
	}
}

// ---------------------------------------------------------------------------
// Structs
// ---------------------------------------------------------------------------

// Monitor represents a LateCron monitor resource.
type Monitor struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Slug             string            `json:"slug"`
	Type             string            `json:"type"`
	Status           string            `json:"status"`
	IntervalSeconds  int               `json:"interval_seconds"`
	GraceSeconds     int               `json:"grace_seconds"`
	TargetURL        *string           `json:"target_url"`
	TargetMethod     string            `json:"target_method"`
	TargetHeaders    map[string]string `json:"target_headers"`
	TargetBody       *string           `json:"target_body"`
	RetryEnabled     bool              `json:"retry_enabled"`
	Tags             []string          `json:"tags"`
	AssignedTo       []string          `json:"assigned_to"`
	QstashScheduleID *string           `json:"qstash_schedule_id"`
	LastPingAt       *string           `json:"last_ping_at"`
	NextExpectedAt   *string           `json:"next_expected_at"`
	DownReason       *string           `json:"down_reason"`
	CreatedAt        string            `json:"created_at"`
	UpdatedAt        string            `json:"updated_at"`
}

// CreateMonitorInput is the request body for creating a monitor.
type CreateMonitorInput struct {
	Name            string            `json:"name"`
	Type            string            `json:"type"`
	IntervalSeconds int               `json:"interval_seconds"`
	GraceSeconds    int               `json:"grace_seconds"`
	TargetURL       *string           `json:"target_url,omitempty"`
	TargetMethod    string            `json:"target_method,omitempty"`
	TargetHeaders   map[string]string `json:"target_headers,omitempty"`
	TargetBody      *string           `json:"target_body,omitempty"`
	RetryEnabled    *bool             `json:"retry_enabled,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
}

// UpdateMonitorInput is the request body for updating a monitor. All fields
// are optional; only non-nil fields are included in the JSON payload.
type UpdateMonitorInput struct {
	Name            *string           `json:"name,omitempty"`
	IntervalSeconds *int              `json:"interval_seconds,omitempty"`
	GraceSeconds    *int              `json:"grace_seconds,omitempty"`
	TargetURL       *string           `json:"target_url,omitempty"`
	TargetMethod    *string           `json:"target_method,omitempty"`
	TargetHeaders   map[string]string `json:"target_headers,omitempty"`
	TargetBody      *string           `json:"target_body,omitempty"`
	RetryEnabled    *bool             `json:"retry_enabled,omitempty"`
}

// CreateMonitorResponse is the API response envelope for monitor creation.
type CreateMonitorResponse struct {
	Monitor Monitor `json:"monitor"`
	PingURL string  `json:"ping_url"`
}

// GetMonitorResponse is the API response envelope for fetching a single monitor.
type GetMonitorResponse struct {
	Monitor Monitor `json:"monitor"`
}

// ListMonitorsResponse is the API response envelope for listing monitors.
type ListMonitorsResponse struct {
	Monitors []Monitor `json:"monitors"`
}

// AlertChannel represents a LateCron alert channel.
type AlertChannel struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Config    map[string]interface{} `json:"config"`
	Enabled   bool                   `json:"enabled"`
	CreatedAt string                 `json:"created_at"`
}

// CreateAlertChannelInput is the request body for creating an alert channel.
type CreateAlertChannelInput struct {
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config"`
}

// ListAlertChannelsResponse is the API response envelope for listing alert channels.
type ListAlertChannelsResponse struct {
	Channels []AlertChannel `json:"channels"`
}

// CreateAlertChannelResponse is the API response envelope for creating an alert channel.
type CreateAlertChannelResponse struct {
	Channel AlertChannel `json:"channel"`
}

// ---------------------------------------------------------------------------
// Internal HTTP helpers
// ---------------------------------------------------------------------------

func (c *Client) newRequest(ctx context.Context, method, path string, body interface{}) (*http.Request, error) {
	url := c.BaseURL + path

	var bodyReader io.Reader
	var bodyData []byte
	if body != nil {
		var err error
		bodyData, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshalling request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyData)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("User-Agent", c.UserAgent)

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		// Allow the body to be replayed on retries (e.g. 429).
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(bodyData)), nil
		}
	}

	return req, nil
}

// doRequest executes an HTTP request with retry logic for 429 responses.
func (c *Client) doRequest(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// Reset the request body for retries (the prior Do() consumed it).
		if attempt > 0 && req.GetBody != nil {
			req.Body, _ = req.GetBody()
		}

		resp, err = c.HTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("executing request: %w", err)
		}

		if resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}

		// Rate limited — close body and backoff before retry.
		resp.Body.Close()

		if attempt == maxRetries {
			return nil, fmt.Errorf("rate limited after %d retries (429)", maxRetries+1)
		}

		backoff := time.Duration(math.Pow(2, float64(attempt))) * initialBackoff
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(backoff):
		}
	}

	// Unreachable but satisfies the compiler.
	return resp, nil
}

// readBody reads and closes the response body.
func readBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// checkError returns a descriptive error for non-2xx responses.
func checkError(resp *http.Response, body []byte) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
}

// ---------------------------------------------------------------------------
// Monitor methods
// ---------------------------------------------------------------------------

// CreateMonitor creates a new monitor and returns it along with the ping URL
// embedded in the response.
func (c *Client) CreateMonitor(ctx context.Context, input CreateMonitorInput) (*Monitor, string, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/crons", input)
	if err != nil {
		return nil, "", err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, "", err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, "", fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, "", err
	}

	var result CreateMonitorResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, "", fmt.Errorf("decoding response: %w", err)
	}

	return &result.Monitor, result.PingURL, nil
}

// GetMonitor fetches a single monitor by ID. Returns (nil, nil) if the
// monitor is not found (404).
func (c *Client) GetMonitor(ctx context.Context, id string) (*Monitor, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/api/crons/"+id, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result GetMonitorResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result.Monitor, nil
}

// UpdateMonitor updates a monitor by ID with the given fields.
func (c *Client) UpdateMonitor(ctx context.Context, id string, input UpdateMonitorInput) (*Monitor, error) {
	req, err := c.newRequest(ctx, http.MethodPatch, "/api/crons/"+id, input)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result GetMonitorResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result.Monitor, nil
}

// DeleteMonitor deletes a monitor by ID. A 404 is treated as success
// (the resource is already gone).
func (c *Client) DeleteMonitor(ctx context.Context, id string) error {
	req, err := c.newRequest(ctx, http.MethodDelete, "/api/crons/"+id, nil)
	if err != nil {
		return err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return err
	}

	body, err := readBody(resp)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return checkError(resp, body)
}

// ListMonitors lists monitors filtered by status.
func (c *Client) ListMonitors(ctx context.Context, status string) ([]Monitor, error) {
	path := "/api/crons"
	if status != "" {
		path += "?status=" + status
	}

	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result ListMonitorsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return result.Monitors, nil
}

// PauseMonitor pauses a monitor by ID.
func (c *Client) PauseMonitor(ctx context.Context, id string) (*Monitor, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/crons/"+id+"/pause", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result GetMonitorResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result.Monitor, nil
}

// ResumeMonitor resumes a paused monitor by ID.
func (c *Client) ResumeMonitor(ctx context.Context, id string) (*Monitor, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/crons/"+id+"/resume", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result GetMonitorResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result.Monitor, nil
}

// ---------------------------------------------------------------------------
// Alert Channel methods
// ---------------------------------------------------------------------------

// CreateAlertChannel creates a new alert channel.
func (c *Client) CreateAlertChannel(ctx context.Context, input CreateAlertChannelInput) (*AlertChannel, error) {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/alert-channels", input)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result CreateAlertChannelResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result.Channel, nil
}

// GetAlertChannel fetches a single alert channel by ID by listing all channels
// and filtering. Returns (nil, nil) if not found.
func (c *Client) GetAlertChannel(ctx context.Context, id string) (*AlertChannel, error) {
	channels, err := c.ListAlertChannels(ctx)
	if err != nil {
		return nil, err
	}

	for _, ch := range channels {
		if ch.ID == id {
			return &ch, nil
		}
	}

	return nil, nil
}

// UpdateAlertChannel updates the enabled state of an alert channel.
func (c *Client) UpdateAlertChannel(ctx context.Context, id string, enabled bool) (*AlertChannel, error) {
	payload := map[string]interface{}{
		"enabled": enabled,
	}

	req, err := c.newRequest(ctx, http.MethodPatch, "/api/alert-channels/"+id, payload)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result CreateAlertChannelResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return &result.Channel, nil
}

// DeleteAlertChannel deletes an alert channel by ID. A 404 is treated as
// success (the resource is already gone).
func (c *Client) DeleteAlertChannel(ctx context.Context, id string) error {
	req, err := c.newRequest(ctx, http.MethodDelete, "/api/alert-channels/"+id, nil)
	if err != nil {
		return err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return err
	}

	body, err := readBody(resp)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return checkError(resp, body)
}

// ListAlertChannels lists all alert channels.
func (c *Client) ListAlertChannels(ctx context.Context) ([]AlertChannel, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/api/alert-channels", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	body, err := readBody(resp)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if err := checkError(resp, body); err != nil {
		return nil, err
	}

	var result ListAlertChannelsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return result.Channels, nil
}
