package tandoor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type ResourceService[T any] struct {
	client   *Client
	endpoint string
}

func (s *ResourceService[T]) Search(ctx context.Context, query string, kv ...string) ([]T, error) {
	params := constructParams(map[string]string{"query": query}, kv...)
	endpoint := constructURL(s.endpoint, params)

	body, err := s.client.Request(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Results []T `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("invalid search response: %w", err)
	}

	return resp.Results, nil
}

func (s *ResourceService[T]) All(ctx context.Context, kv ...string) ([]T, error) {
	params := constructParams(map[string]string{"page_size": "100"}, kv...)
	endpoint := constructURL(s.endpoint, params)

	return RequestAllPages[T](ctx, s.client, endpoint)
}

func (s *ResourceService[T]) Create(ctx context.Context, payload []byte) (T, error) {
	var created T

	body, err := s.client.Request(ctx, http.MethodPost, s.endpoint, payload)
	if err != nil {
		return created, err
	}

	if err := json.Unmarshal(body, &created); err != nil {
		return created, fmt.Errorf("invalid create response: %w", err)
	}

	return created, nil
}
