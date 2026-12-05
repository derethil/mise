package cliutil

import (
	"context"
	"errors"
	"fmt"

	"github.com/derethil/mise/internal/tandoor"
)

var ErrTandoorAIUnavailable = errors.New("tandoor AI unavailable")

func SelectTandoorAIProvider(ctx context.Context, client *tandoor.Client) (tandoor.AIProvider, error) {
	space, err := client.Spaces.Current(ctx)
	if err != nil {
		return tandoor.AIProvider{}, tandoorAIError(err)
	}

	if !space.AIEnabled {
		return tandoor.AIProvider{}, ErrWithUserMessage(ErrTandoorAIUnavailable,
			"AI features are disabled for your Tandoor space. Enable them in Tandoor's space settings and try again.")
	}

	aiProviders, err := client.AIProviders.ListAIProviders(ctx)
	if err != nil {
		return tandoor.AIProvider{}, tandoorAIError(err)
	}

	switch len(aiProviders) {
	case 0:
		return tandoor.AIProvider{}, ErrWithUserMessage(ErrTandoorAIUnavailable,
			"No AI providers are configured in Tandoor. Add one in Tandoor's AI settings and try again.")
	case 1:
		return aiProviders[0], nil
	}

	labels := make([]string, len(aiProviders))
	defaultIndex := -1

	for i, provider := range aiProviders {
		labels[i] = fmt.Sprintf("%s (%s)", provider.Name, provider.ModelName)

		if space.AIDefaultProviderID != nil && provider.ID == *space.AIDefaultProviderID {
			labels[i] += " - default"
			defaultIndex = i
		}
	}

	index, err := SelectIndexWithDefault("Select a Tandoor AI provider", labels, defaultIndex)
	if err != nil {
		return tandoor.AIProvider{}, err
	}

	return aiProviders[index], nil
}

func tandoorAIError(err error) error {
	if errors.Is(err, tandoor.ErrTandoorNotFound) {
		return ErrWithUserMessage(err, "Could not load AI settings from Tandoor. Your Tandoor version may not support AI features.")
	}

	return TandoorUserError(err)
}
