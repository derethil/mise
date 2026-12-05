package tandoor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type SpaceService struct {
	client *Client
}

type Space struct {
	ID                  int  `json:"id"`
	AIEnabled           bool `json:"ai_enabled"`
	AIDefaultProviderID *int `json:"ai_default_provider_id"`
}

func (s *SpaceService) Current(ctx context.Context) (Space, error) {
	var space Space

	body, err := s.client.Request(ctx, http.MethodGet, "space/current/", nil)
	if err != nil {
		return space, err
	}

	if err := json.Unmarshal(body, &space); err != nil {
		return space, fmt.Errorf("invalid space response: %w", err)
	}

	return space, nil
}
