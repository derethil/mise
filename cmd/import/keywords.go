package importcmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/derethil/mise/internal/ai/features/assign-keywords"
	"github.com/derethil/mise/internal/cliutil"
	"github.com/derethil/mise/internal/config"
	"github.com/derethil/mise/internal/tandoor"
)

func ensureKeywordSchema(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err == nil && strings.TrimSpace(string(data)) == "" {
		err = fmt.Errorf("keyword schema at %s is empty", path)
	}
	if err != nil {
		return "", cliutil.ErrWithUserMessage(err,
			"Assigning keywords needs a keyword schema, but none was found at %s. Set keywords.schema_file, or turn off import.keywords (--keyword=false).", path)
	}

	return strings.TrimSpace(string(data)), nil
}

func assignKeywords(ctx context.Context, tclient *tandoor.Client, feature *assignkeywords.Feature, model string, cfg config.Config, id int) error {
	recipe, err := tclient.Recipes.Get(ctx, id)
	if err != nil {
		return err
	}

	onProgress := cliutil.PrintProgress()
	assigned, vocabulary, err := feature.AssignKeywords(ctx, recipe, func(p assignkeywords.Progress) error {
		return onProgress(cliutil.Progress{
			Label:     recipe.Name,
			Status:    p.Status,
			Total:     int64(p.Total),
			Completed: int64(p.Completed),
		})
	})
	if err != nil {
		return cliutil.AIUserError(err, model)
	}

	updated, changes, err := assigned.Apply(recipe.JSON(), vocabulary, assignkeywords.ApplyOptions{Protect: cfg.Keywords.Keep})
	if err != nil {
		return err
	}

	if !assignkeywords.HasChanges(changes) {
		return nil
	}

	if err := tclient.Recipes.Update(ctx, id, updated); err != nil {
		return err
	}

	for _, change := range changes {
		fmt.Println(change)
	}

	return nil
}
