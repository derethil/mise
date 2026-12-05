//go:build integration

package tandoor_test

import (
	"context"
	"fmt"

	"github.com/derethil/mise/internal/tandoor"
)

const setDefaultProviderScript = `
from cookbook.models import Space

Space.objects.filter(name=%q).update(ai_default_provider_id=%d)
`

func (s *TandoorSuite) createAIProvider(ctx context.Context, name, model string) tandoor.AIProvider {
	return createResource[tandoor.AIProvider](s, ctx, "ai-provider", map[string]any{
		"name":       name,
		"model_name": model,
		"api_key":    "integration-test-key",
		"url":        "http://127.0.0.1:1",
	})
}

func (s *TandoorSuite) setDefaultAIProvider(ctx context.Context, id int) {
	script := fmt.Sprintf(setDefaultProviderScript, tandoorSpace, id)

	code, output := s.exec(ctx, []string{venvPython, "manage.py", "shell", "-c", script})
	s.Require().Zero(code, "setting the default AI provider exited %d: %s", code, output)
}

func (s *TandoorSuite) TestAIProviders() {
	ctx := s.T().Context()

	first := s.createAIProvider(ctx, "mise-provider-a", "mise-model-a")
	second := s.createAIProvider(ctx, "mise-provider-b", "mise-model-b")

	s.Run("ListIncludesCreatedProviders", func() {
		providers, err := s.client.AIProviders.ListAIProviders(ctx)
		s.Require().NoError(err)

		s.Contains(providers, first)
		s.Contains(providers, second)
	})

	s.Run("FieldsDecode", func() {
		s.NotZero(first.ID)
		s.Equal("mise-provider-a", first.Name)
		s.Equal("mise-model-a", first.ModelName)
	})

	s.Run("CurrentSpaceHasAIEnabled", func() {
		space, err := s.client.Spaces.Current(ctx)
		s.Require().NoError(err)

		s.NotZero(space.ID)
		s.True(space.AIEnabled)
	})

	s.Run("CurrentSpaceReportsDefaultProvider", func() {
		s.setDefaultAIProvider(ctx, second.ID)

		space, err := s.client.Spaces.Current(ctx)
		s.Require().NoError(err)

		s.Require().NotNil(space.AIDefaultProviderID, "the space response carries no ai_default_provider_id")
		s.Equal(second.ID, *space.AIDefaultProviderID)
	})
}

func (s *TandoorSuite) TestSortStepsEndpointExists() {
	payload := []byte(`{"name": "mise-sort", "steps": []}`)

	_, err := s.client.Recipes.SortSteps(s.T().Context(), 0, payload)

	s.Require().Error(err, "sorting with no provider should be rejected")
	s.NotErrorIs(err, tandoor.ErrTandoorNotFound, "this tandoor has no ai-step-sort endpoint")
	s.ErrorIs(err, tandoor.ErrTandoorRequestFailed)
}
