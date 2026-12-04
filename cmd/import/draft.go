package importcmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/derethil/mise/internal/ai/features/draft-recipe"
	"github.com/derethil/mise/internal/cliutil"
	"github.com/derethil/mise/internal/video"
)

var errNotARecipe = errors.New("video does not contain a recipe")

func draftRecipe(ctx context.Context, feature *draftrecipe.Feature, model string, media video.Media, transcript string) (draftrecipe.DraftedRecipe, error) {
	slog.InfoContext(ctx, "Drafting the recipe...")

	recipe, err := feature.DraftRecipe(ctx, draftrecipe.DraftRecipeInput{
		Uploader:    media.Source.Uploader,
		Description: media.Source.Description,
		Transcript:  transcript,
	})
	if err != nil {
		return recipe, cliutil.AIUserError(err, model)
	}

	if !recipe.IsRecipe {
		return recipe, cliutil.ErrWithUserMessage(errNotARecipe,
			"This video doesn't appear to contain a recipe: %s.", strings.TrimSuffix(recipe.RejectionReason, "."))
	}

	return recipe, nil
}

func printRecipe(recipe draftrecipe.DraftedRecipe) error {
	out, err := json.MarshalIndent(recipe, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(out))

	return nil
}
