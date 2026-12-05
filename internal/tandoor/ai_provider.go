package tandoor

import "context"

type AIProviderService struct{ ResourceService[AIProvider] }

type AIProvider struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ModelName string `json:"model_name"`
}

func (s *AIProviderService) ListAIProviders(ctx context.Context, kv ...string) ([]AIProvider, error) {
	return s.All(ctx, kv...)
}
