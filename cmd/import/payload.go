package importcmd

import (
	"encoding/json"
	"fmt"

	"github.com/derethil/mise/internal/ai/features/clean-ingredients"
	"github.com/derethil/mise/internal/ai/features/draft-recipe"
)

func buildPayload(recipe draftrecipe.DraftedRecipe, rows []cleaningredients.CleanedRow, sourceURL string) ([]byte, error) {
	if len(rows) != len(recipe.Ingredients) {
		return nil, fmt.Errorf("have %d cleaned rows for %d drafted ingredients", len(rows), len(recipe.Ingredients))
	}

	ingredients := make([]json.RawMessage, 0, len(rows))
	for i, row := range rows {
		if row.Kind == cleaningredients.KindJunk {
			continue
		}

		ingredient, err := cleaningredients.NewIngredient(row, recipe.Ingredients[i], len(ingredients))
		if err != nil {
			return nil, err
		}

		ingredients = append(ingredients, json.RawMessage(ingredient))
	}

	instructions := recipe.Steps
	if len(instructions) == 0 {
		instructions = []string{""}
	}

	steps := make([]map[string]any, len(instructions))
	for i, instruction := range instructions {
		steps[i] = map[string]any{
			"instruction": instruction,
			"order":       i,
			"ingredients": []json.RawMessage{},
		}
	}
	steps[0]["ingredients"] = ingredients

	payload := map[string]any{
		"name":         recipe.Name,
		"description":  recipe.Description,
		"source_url":   sourceURL,
		"internal":     true,
		"keywords":     []any{},
		"working_time": recipe.WorkingTime,
		"waiting_time": recipe.WaitingTime,
		"steps":        steps,
	}

	if recipe.Servings > 0 {
		payload["servings"] = recipe.Servings
	}

	return json.MarshalIndent(payload, "", "  ")
}
