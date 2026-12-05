// Package tandoor implements a minimal client around the Tandoor API.
package tandoor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/derethil/mise/internal/config"
)

const (
	defaultTimeout = 30 * time.Second
	aiTimeout      = 5 * time.Minute
	maxErrorDetail = 500
)

var skipResponseLogEndpoints = []string{"/openapi/"}

type Client struct {
	baseURL    string
	rootURL    string
	token      string
	timeout    time.Duration
	httpClient *http.Client

	Recipes     *RecipeService
	Foods       *FoodService
	Units       *UnitService
	Keywords    *KeywordService
	AIProviders *AIProviderService
	Spaces      *SpaceService
}

func NewClient(baseURL, token string) *Client {
	rootURL := strings.TrimRight(baseURL, "/")

	c := &Client{
		baseURL:    rootURL + "/api",
		rootURL:    rootURL,
		token:      token,
		timeout:    defaultTimeout,
		httpClient: &http.Client{},
	}

	c.Recipes = &RecipeService{ResourceService[*Recipe]{client: c, endpoint: "recipe/"}}
	c.Foods = &FoodService{ResourceService[Food]{client: c, endpoint: "food/"}}
	c.Units = &UnitService{ResourceService[Unit]{client: c, endpoint: "unit/"}}
	c.Keywords = &KeywordService{ResourceService[Keyword]{client: c, endpoint: "keyword/"}}
	c.AIProviders = &AIProviderService{ResourceService[AIProvider]{client: c, endpoint: "ai-provider/"}}
	c.Spaces = &SpaceService{client: c}

	return c
}

func FromConfig(cfg config.Config) *Client {
	return NewClient(cfg.Tandoor.BaseURL, cfg.Tandoor.Token)
}

func (c *Client) Request(ctx context.Context, method, endpoint string, payload []byte) ([]byte, error) {
	return c.requestWithTimeout(ctx, c.timeout, method, endpoint, payload)
}

func (c *Client) requestWithTimeout(ctx context.Context, timeout time.Duration, method, endpoint string, payload []byte) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, endpoint)
	return c.requestURL(ctx, timeout, method, url, payload)
}

func (c *Client) requestURL(ctx context.Context, timeout time.Duration, method, url string, payload []byte) ([]byte, error) {
	if payload == nil {
		return c.send(ctx, timeout, method, url, nil, "", "")
	}

	return c.send(ctx, timeout, method, url, payload, "application/json", string(payload))
}

func (c *Client) send(ctx context.Context, timeout time.Duration, method, url string, payload []byte, contentType, logBody string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	slog.DebugContext(ctx, "sending tandoor request",
		slog.String("method", method),
		slog.String("url", url),
		slog.String("request_body", logBody),
	)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if shouldLogResponseBody(url) {
		slog.DebugContext(ctx, "received tandoor response",
			slog.String("url", url),
			slog.Int("status", resp.StatusCode),
			slog.String("response_body", string(respBody)),
		)
	} else {
		slog.DebugContext(ctx, "received tandoor response",
			slog.String("url", url),
			slog.Int("status", resp.StatusCode),
		)
	}

	if resp.StatusCode >= 400 {
		err := fmt.Errorf("request to %s failed: %s%s", url, resp.Status, errorDetail(resp, respBody))

		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return nil, fmt.Errorf("%w: %w", ErrTandoorUnauthorized, err)
		case http.StatusNotFound:
			return nil, fmt.Errorf("%w: %w", ErrTandoorNotFound, err)
		default:
			return nil, fmt.Errorf("%w: %w", ErrTandoorRequestFailed, err)
		}
	}

	respType := resp.Header.Get("Content-Type")
	if respType != "" && !strings.Contains(respType, "json") {
		return nil, fmt.Errorf("%w: %s returned %s instead of JSON", ErrTandoorRequestFailed, resp.Request.URL, respType)
	}

	return respBody, nil
}

func errorDetail(resp *http.Response, body []byte) string {
	if !strings.Contains(resp.Header.Get("Content-Type"), "json") {
		return ""
	}

	var compact bytes.Buffer
	if err := json.Compact(&compact, body); err != nil || compact.Len() == 0 {
		return ""
	}

	detail := compact.String()
	if len(detail) > maxErrorDetail {
		detail = detail[:maxErrorDetail] + "…"
	}

	return ": " + detail
}

func shouldLogResponseBody(url string) bool {
	for _, endpoint := range skipResponseLogEndpoints {
		if strings.Contains(url, endpoint) {
			return false
		}
	}

	return true
}

func (c *Client) TestConnection(ctx context.Context) error {
	endpoint := constructURL("meal-type/", map[string]string{"page_size": "1"})
	_, err := c.Request(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}

	return nil
}

type paginatedResponse[T any] struct {
	Results []T     `json:"results"`
	Next    *string `json:"next"`
}

func RequestAllPages[T any](ctx context.Context, c *Client, endpoint string) ([]T, error) {
	var all []T

	for endpoint != "" {
		body, err := c.Request(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}

		var page paginatedResponse[T]
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("invalid paginated response from %s: %w", endpoint, err)
		}
		all = append(all, page.Results...)

		endpoint = ""
		if page.Next != nil {
			endpoint = strings.TrimPrefix(*page.Next, c.baseURL+"/")
		}
	}

	return all, nil
}

func constructURL(endpoint string, params map[string]string) string {
	qParams := url.Values{}

	for k, v := range params {
		qParams.Set(k, v)
	}

	if len(qParams) == 0 {
		return endpoint
	}

	return fmt.Sprintf("%s?%s", endpoint, qParams.Encode())
}

func constructParams(defaults map[string]string, kv ...string) map[string]string {
	for i := 0; i < len(kv)-1; i += 2 {
		defaults[kv[i]] = kv[i+1]
	}

	return defaults
}
