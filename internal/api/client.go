package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/harbr/tui/internal/models"
)

type HTTPError struct {
	Status int
	Code   string
	Msg    string
}

func (e *HTTPError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code != "" {
		return fmt.Sprintf("http %d: %s (%s)", e.Status, e.Msg, e.Code)
	}
	return fmt.Sprintf("http %d: %s", e.Status, e.Msg)
}

func decodeHTTPError(resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		Err  string `json:"error"`
		Code string `json:"code"`
	}
	_ = json.Unmarshal(b, &out)
	msg := strings.TrimSpace(out.Err)
	if msg == "" {
		msg = strings.TrimSpace(string(b))
	}
	if msg == "" {
		msg = resp.Status
	}
	return &HTTPError{Status: resp.StatusCode, Code: out.Code, Msg: msg}
}

type Client struct {
	baseURL string
	hc      *http.Client

	mu    sync.Mutex
	token Token
}

func New(baseURL string, t Token) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		hc:      &http.Client{Timeout: 30 * time.Second},
		token:   t,
	}
}

// NewFromDisk loads ~/.harbr/token.json. If absent/invalid it returns (nil, nil).
// If expired, it will attempt a refresh; on refresh failure, it returns (nil, nil).
func NewFromDisk(baseURL string) (*Client, error) {
	tok, err := LoadTokenFromDisk()
	if err != nil {
		return nil, err
	}
	if tok == nil {
		return nil, nil
	}
	c := New(baseURL, *tok)
	if c.token.Valid(time.Now()) {
		return c, nil
	}
	if err := c.Refresh(context.Background()); err != nil {
		return nil, nil
	}
	return c, nil
}

func (c *Client) BaseURL() string { return c.baseURL }

func (c *Client) AccessToken() string {
	return c.tokenSnapshot().AccessToken
}

func (c *Client) tokenSnapshot() Token {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.token
}

func (c *Client) setToken(t Token) {
	c.mu.Lock()
	c.token = t
	c.mu.Unlock()
}

func (c *Client) Login(ctx context.Context, email, password string) error {
	t, err := login(ctx, c.hc, c.baseURL, email, password)
	if err != nil {
		return err
	}
	c.setToken(t)
	return SaveTokenToDisk(t)
}

func (c *Client) Refresh(ctx context.Context) error {
	cur := c.tokenSnapshot()
	if cur.RefreshToken == "" {
		return errors.New("missing refresh token")
	}
	next, err := refresh(ctx, c.hc, c.baseURL, cur)
	if err != nil {
		return err
	}
	c.setToken(next)
	return SaveTokenToDisk(next)
}

func (c *Client) doJSON(ctx context.Context, method, path string, in any, out any) error {
	return c.doJSONWithRefresh(ctx, method, path, in, out, true)
}

func (c *Client) doJSONWithRefresh(ctx context.Context, method, path string, in any, out any, allowRefresh bool) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	url := c.baseURL + path
	req, _ := http.NewRequestWithContext(ctx, method, url, body)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	tok := c.tokenSnapshot()
	if tok.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized && allowRefresh {
		if err := c.Refresh(ctx); err == nil {
			return c.doJSONWithRefresh(ctx, method, path, in, out, false)
		}
		_ = ClearTokenFromDisk()
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decodeHTTPError(resp)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) ListApps(ctx context.Context) ([]models.App, error) {
	var resp struct {
		Apps []models.App `json:"apps"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/apps", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Apps, nil
}

type AppDetail struct {
	App      models.App `json:"app"`
	Services []struct {
		Name string `json:"name"`
	} `json:"services"`
	Routes []struct {
		FullURL string `json:"full_url"`
		Domain  string `json:"domain"`
	} `json:"routes"`
}

func (c *Client) GetApp(ctx context.Context, slug string) (*AppDetail, error) {
	var resp AppDetail
	if err := c.doJSON(ctx, http.MethodGet, "/api/apps/"+slug, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetEnv(ctx context.Context, slug string) ([]models.EnvVar, error) {
	var resp struct {
		Vars []models.EnvVar `json:"vars"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/apps/"+slug+"/env", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Vars, nil
}

func (c *Client) UpsertEnv(ctx context.Context, slug, key, value string, isSecret bool) error {
	_, err := c.doNoContent(ctx, http.MethodPatch, "/api/apps/"+slug+"/env/"+key, map[string]any{"value": value, "is_secret": isSecret})
	return err
}

func (c *Client) DeleteEnv(ctx context.Context, slug, key string) error {
	_, err := c.doNoContent(ctx, http.MethodDelete, "/api/apps/"+slug+"/env/"+key, nil)
	return err
}

func (c *Client) TriggerDeploy(ctx context.Context, slug string) error {
	return c.doJSON(ctx, http.MethodPost, "/api/apps/"+slug+"/deploy", nil, nil)
}

func (c *Client) ToggleStartStop(ctx context.Context, slug string, running bool) error {
	path := "/api/apps/" + slug + "/start"
	if running {
		path = "/api/apps/" + slug + "/stop"
	}
	return c.doJSON(ctx, http.MethodPost, path, nil, nil)
}

type QueueSlot struct {
	Position   int    `json:"position"`
	DeployID   string `json:"deploy_id"`
	AppSlug    string `json:"app_slug"`
	CommitSha  string `json:"commit_sha"`
	CommitMsg  string `json:"commit_msg"`
	Status     string `json:"status"`
	ElapsedSec int    `json:"elapsed_sec"`
}

type Queue struct {
	MaxConcurrent int         `json:"max_concurrent"`
	ActiveCount   int         `json:"active_count"`
	QueuedCount   int         `json:"queued_count"`
	Slots         []QueueSlot `json:"slots"`
}

func (c *Client) GetQueue(ctx context.Context) (*Queue, error) {
	var q Queue
	if err := c.doJSON(ctx, http.MethodGet, "/api/queue", nil, &q); err != nil {
		return nil, err
	}
	return &q, nil
}

func (c *Client) ListDomains(ctx context.Context) ([]models.Domain, error) {
	var doms []models.Domain
	if err := c.doJSON(ctx, http.MethodGet, "/api/domains", nil, &doms); err != nil {
		return nil, err
	}
	return doms, nil
}

func (c *Client) doNoContent(ctx context.Context, method, path string, in any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	url := c.baseURL + path
	req, _ := http.NewRequestWithContext(ctx, method, url, body)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	tok := c.tokenSnapshot()
	if tok.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		if err := c.Refresh(ctx); err == nil {
			return c.doNoContent(ctx, method, path, in)
		}
		_ = ClearTokenFromDisk()
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, decodeHTTPError(resp)
	}
	return resp, nil
}
