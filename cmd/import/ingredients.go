package importcmd

import (
	"context"

	"github.com/derethil/mise/internal/ai/features/clean-ingredients"
	"github.com/derethil/mise/internal/ai/features/draft-recipe"
	"github.com/derethil/mise/internal/cliutil"
)

func cleanIngredients(ctx context.Context, feature *cleaningredients.Feature, model string, recipe draftrecipe.DraftedRecipe) ([]cleaningredients.CleanedRow, error) {
	onProgress := cliutil.PrintProgress()

	cleaned, err := feature.CleanRows(ctx, recipe.Ingredients, func(p cleaningredients.Progress) error {
		return onProgress(cliutil.Progress{
			Label:     recipe.Name,
			Status:    "matching ingredients",
			Total:     int64(p.Total),
			Completed: int64(p.Completed),
		})
	})
	if err != nil {
		return nil, cliutil.AIUserError(err, model)
	}

	return cleaned.Ingredients, nil
}
