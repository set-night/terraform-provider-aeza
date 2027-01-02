package aeza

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
	BaseURL, APIKey string
	HTTPClient      *http.Client
}

type APIError struct {
	Method     string
	Path       string
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Aeza API %s %s: HTTP %d: %s", e.Method, e.Path, e.StatusCode, e.Body)
}

func IsNotFound(err error) bool {
	apiErr, ok := err.(*APIError)
	return ok && apiErr.StatusCode == http.StatusNotFound
}

func NewClient(baseURL, apiKey string, timeout time.Duration) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("Aeza API key is required")
	}
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid Aeza base URL")
	}
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey, HTTPClient: &http.Client{Timeout: timeout}}, nil
}
func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = b
	}

	maxAttempts := 1
	if method == http.MethodGet {
		maxAttempts = 3
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+"/v2"+path, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("X-API-KEY", c.APIKey)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			return err
		}
		responseBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out != nil && len(responseBody) > 0 {
				if err := json.Unmarshal(responseBody, out); err != nil {
					return fmt.Errorf("decode Aeza API response: %w", err)
				}
			}
			return nil
		}
		if attempt < maxAttempts && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) {
			backoff := time.Duration(attempt*attempt) * 200 * time.Millisecond
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		return &APIError{Method: method, Path: path, StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(responseBody))}
	}
	return fmt.Errorf("Aeza API %s %s: request attempts exhausted", method, path)
}

type Service struct {
	ID          int64          `json:"id"`
	Name        string         `json:"name"`
	ProductID   int64          `json:"productId"`
	Status      string         `json:"status"`
	IP          string         `json:"ip"`
	Parameters  map[string]any `json:"parameters"`
	AutoProlong bool           `json:"autoProlong"`
	CreatedAt   string         `json:"createdAt"`
	UpdatedAt   string         `json:"updatedAt"`
	ExpiresAt   string         `json:"expiresAt"`
}
type ServicesResponse struct {
	Items []Service `json:"items"`
	Total int       `json:"total"`
}

func (c *Client) ListServices(ctx context.Context) (ServicesResponse, error) {
	const pageSize = 1000
	var result ServicesResponse
	for offset := 0; ; offset += pageSize {
		var page ServicesResponse
		if err := c.do(ctx, http.MethodGet, fmt.Sprintf("/services?offset=%d&limit=%d", offset, pageSize), nil, &page); err != nil {
			return result, err
		}
		result.Items = append(result.Items, page.Items...)
		result.Total = page.Total
		if len(page.Items) == 0 || (page.Total > 0 && len(result.Items) >= page.Total) || (page.Total <= 0 && len(page.Items) < pageSize) {
			return result, nil
		}
	}
}
func (c *Client) GetService(ctx context.Context, id int64) (Service, error) {
	var r Service
	err := c.do(ctx, http.MethodGet, "/services/"+strconv.FormatInt(id, 10), nil, &r)
	return r, err
}

// ResolveCreatedService handles Aeza's asynchronous order endpoint. Some API
// responses contain the service id immediately, while others return an order
// envelope and expose the service only after provisioning completes.
func (c *Client) ResolveCreatedService(ctx context.Context, candidateID int64, name string, wait time.Duration) (Service, error) {
	deadline := time.Now().Add(wait)
	interval := time.Second
	for {
		if candidateID > 0 {
			service, err := c.GetService(ctx, candidateID)
			if err == nil && service.ID > 0 {
				return service, nil
			}
		}

		list, err := c.ListServices(ctx)
		if err == nil {
			var matches []Service
			for _, service := range list.Items {
				if name != "" && service.Name == name {
					matches = append(matches, service)
				}
			}
			if len(matches) == 1 {
				return matches[0], nil
			}
			if len(matches) > 1 {
				return Service{}, fmt.Errorf("Aeza created multiple services named %q; import the intended service by id", name)
			}
		}

		if time.Now().After(deadline) {
			return Service{}, fmt.Errorf("Aeza service %q was not visible after %s; inspect the account and import the service by id", name, wait)
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return Service{}, ctx.Err()
		case <-timer.C:
		}
		if interval < 15*time.Second {
			interval *= 2
		}
	}
}

type OrderItem struct {
	ProductID   int64          `json:"productId"`
	Count       int            `json:"count"`
	Name        string         `json:"name"`
	Term        string         `json:"term"`
	TermCount   int            `json:"termCount"`
	AutoProlong bool           `json:"autoProlong"`
	Parameters  map[string]any `json:"parameters"`
	SSHKeyIDs   []int64        `json:"sshKeyIds,omitempty"`
}

func (c *Client) CreateService(ctx context.Context, method string, item OrderItem) (map[string]any, error) {
	var r map[string]any
	err := c.do(ctx, http.MethodPost, "/services/orders", map[string]any{"method": method, "orders": []OrderItem{item}}, &r)
	return r, err
}
func (c *Client) EditService(ctx context.Context, id int64, name string, auto *bool) error {
	body := map[string]any{}
	if name != "" {
		body["name"] = name
	}
	if auto != nil {
		body["autoProlong"] = *auto
	}
	return c.do(ctx, http.MethodPatch, "/services/"+strconv.FormatInt(id, 10), body, nil)
}
func (c *Client) DeleteService(ctx context.Context, id int64) error {
	return c.do(ctx, http.MethodDelete, "/services/"+strconv.FormatInt(id, 10), nil, nil)
}
func (c *Client) ControlService(ctx context.Context, id int64, action string) error {
	switch action {
	case "resume", "suspend", "restart":
	default:
		return fmt.Errorf("unsupported action %q", action)
	}
	return c.do(ctx, http.MethodPost, "/services/"+strconv.FormatInt(id, 10)+"/ctl/"+action, nil, nil)
}

type IPv4 struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Gateway string `json:"gateway"`
	Mask    string `json:"mask"`
	Domain  string `json:"domain"`
}
type IPv4Response struct {
	Items []IPv4 `json:"items"`
	Total int    `json:"total"`
}

func (c *Client) ListIPv4(ctx context.Context, id int64) (IPv4Response, error) {
	var r IPv4Response
	err := c.do(ctx, http.MethodGet, "/services/"+strconv.FormatInt(id, 10)+"/networks/ipv4", nil, &r)
	return r, err
}
func (c *Client) BuyIPv4(ctx context.Context, id int64, method, domain string) (map[string]any, error) {
	var r map[string]any
	err := c.do(ctx, http.MethodPost, "/services/"+strconv.FormatInt(id, 10)+"/networks/ipv4", map[string]any{"method": method, "domain": domain}, &r)
	return r, err
}
func (c *Client) DeleteIPv4(ctx context.Context, id int64, key string) error {
	numericKey, err := strconv.ParseInt(key, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid Aeza IPv4 key %q: %w", key, err)
	}
	return c.do(ctx, http.MethodDelete, "/services/"+strconv.FormatInt(id, 10)+"/networks/ipv4", map[string]any{"key": numericKey}, nil)
}
func (c *Client) MakeMainIPv4(ctx context.Context, id int64, externalID string) error {
	return c.do(ctx, http.MethodPost, "/services/"+strconv.FormatInt(id, 10)+"/networks/ipv4/"+url.PathEscape(externalID)+"/make-main", nil, nil)
}
func (c *Client) EditPTR(ctx context.Context, id int64, externalID, domain string) error {
	return c.do(ctx, http.MethodPost, "/services/"+strconv.FormatInt(id, 10)+"/networks/ipv4/"+url.PathEscape(externalID)+"/edit-ptr", map[string]any{"domain": domain}, nil)
}
func (c *Client) ListEndpoint(ctx context.Context, endpoint string) (json.RawMessage, error) {
	var r json.RawMessage
	err := c.do(ctx, http.MethodGet, endpoint, nil, &r)
	return r, err
}
