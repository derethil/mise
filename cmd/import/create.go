package importcmd

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/derethil/mise/internal/ai/features/draft-recipe"
	"github.com/derethil/mise/internal/cliutil"
	"github.com/derethil/mise/internal/tandoor"
	"github.com/derethil/mise/internal/video"
)

func createRecipe(ctx context.Context, tclient *tandoor.Client, payload []byte, media video.Media) (*tandoor.Recipe, error) {
	created, err := tclient.Recipes.Create(ctx, payload)
	if err != nil {
		return nil, cliutil.ErrWithUserMessage(err, "Tandoor rejected the imported recipe: %v", err)
	}

	slog.InfoContext(ctx, fmt.Sprintf("Created recipe %q (ID %d).", created.Name, created.ID), slog.Int("recipe_id", created.ID))

	if media.ThumbnailPath == "" {
		return created, nil
	}

	if err := tclient.Recipes.SetImage(ctx, created.ID, media.ThumbnailPath); err != nil {
		slog.WarnContext(ctx, fmt.Sprintf("Could not set an image on recipe %d: %v", created.ID, err))
	}

	return created, nil
}

func warnUnclearWords(ctx context.Context, recipe draftrecipe.DraftedRecipe, id int) {
	if len(recipe.UnclearWords) == 0 {
		return
	}

	quoted := make([]string, len(recipe.UnclearWords))
	for i, word := range recipe.UnclearWords {
		quoted[i] = fmt.Sprintf("%q", word)
	}

	slog.WarnContext(ctx, fmt.Sprintf(
		"Some words in the audio were unclear and were kept as transcribed: %s. Check recipe %d in Tandoor.",
		strings.Join(quoted, ", "), id,
	))
}
