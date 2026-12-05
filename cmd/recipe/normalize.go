package recipe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/derethil/mise/internal/ai"
	"github.com/derethil/mise/internal/ai/features/clean-ingredients"
	"github.com/derethil/mise/internal/ai/providers"
	"github.com/derethil/mise/internal/backup"
	"github.com/derethil/mise/internal/cliutil"
	"github.com/derethil/mise/internal/config"
	"github.com/derethil/mise/internal/config/section"
	"github.com/derethil/mise/internal/runs"
	"github.com/derethil/mise/internal/tandoor"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var normalizeCmd = &cli.Command{
	Name:     "normalize",
	Usage:    "Normalize a recipe's ingredient amounts, units, and foods using AI",
	Metadata: cliutil.GlobalFlagMetadata(cliutil.ProviderOptions, cliutil.TandoorOptions),
	Arguments: []cli.Argument{
		&cli.IntArg{Name: "id"},
	},
	Flags: append(config.FlagsForCommand("recipe normalize"), []cli.Flag{
		&cli.BoolFlag{
			Name:    "dry-run",
			Usage:   "Log the proposed changes without writing them",
			Aliases: []string{"d"},
		},
		&cli.BoolFlag{
			Name:    "all",
			Aliases: []string{"a"},
			Usage:   "Run on all recipes in the Tandoor instance. Overrides id argument.",
		},
		&cli.BoolFlag{
			Name:    "failed",
			Aliases: []string{"f"},
			Usage:   "Re-run only the recipes that failed on a previous run",
		},
		&cli.BoolFlag{
			Name:    "new",
			Aliases: []string{"n"},
			Usage:   "Run on all recipes that haven't been normalized before",
		},
		&cli.IntFlag{
			Name:  "batch-size",
			Usage: "How many ingredient rows to send to the model per call",
			Value: 2,
		},
	}...),
	Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
		configPath := cliutil.ResolveFlag(cmd, cliutil.GlobalFlagConfig, config.DefaultConfigPath())
		cfg, err := config.Load(cmd, configPath)
		if err != nil {
			return ctx, err
		}

		return config.NewContext(ctx, cfg), nil
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		if err := validateSelector(cmd); err != nil {
			return err
		}

		cfg := config.FromContext(ctx)
		tclient := tandoor.FromConfig(cfg)

		var sortProvider *tandoor.AIProvider
		if cfg.Normalize.SortSteps {
			provider, err := cliutil.SelectTandoorAIProvider(ctx, tclient)
			if err != nil {
				return err
			}
			sortProvider = &provider
		}

		feature, model, cancelOllama, err := cliutil.LoadFeature[*cleaningredients.Feature](ctx, cmd, section.ModelSmall, ai.Deps{Tandoor: tclient})
		if err != nil {
			return cliutil.AIUserError(err, model.String())
		}
		defer func() {
			if cancelOllama != nil {
				cancelOllama()
			}
		}()
		feature.BatchSize = cmd.Int("batch-size")

		cache, err := runs.OpenDefault("normalize")
		if err != nil {
			return cliutil.ErrWithUserMessage(err, "Could not open the run state.")
		}
		defer func() { _ = cache.Close() }()

		dryRun := cmd.Bool("dry-run")

		run := func(ctx context.Context, id int) error {
			return normalizeRecipe(ctx, tclient, feature, model, cfg, id, dryRun, sortProvider, cache)
		}

		if !isBulkRun(cmd) {
			return runSingle(ctx, cache, cmd.IntArg("id"), run)
		}

		return runBulk(ctx, cmd, tclient, cache, run)
	},
}

func normalizeRecipe(ctx context.Context, tclient *tandoor.Client, feature *cleaningredients.Feature, model providers.ModelRef, cfg config.Config, id int, dryRun bool, sortProvider *tandoor.AIProvider, cache *runs.Store) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("recipe %d: %w", id, err)
		}
	}()

	recipe, err := tclient.Recipes.Get(ctx, id)
	if err != nil {
		return cliutil.TandoorUserError(err)
	}

	updated, changes, err := runNormalization(ctx, feature, model, recipe)
	if err != nil {
		return err
	}

	printChanges(ctx, changes)

	sorted := false
	if sortProvider != nil {
		resorted, err := cliutil.SortSteps(ctx, tclient, *sortProvider, updated)
		if err != nil {
			return err
		}

		if !sameSteps(updated, resorted) {
			updated, sorted = resorted, true
			fmt.Println("\nIngredients sorted into steps.")
		}
	}

	if dryRun {
		slog.InfoContext(ctx, "Dry run complete. No changes were written.")
		return nil
	}

	if len(changes) == 0 && !sorted {
		cache.MarkOK(ctx, id)
		return nil
	}

	store := backup.NewStore(cfg.Tandoor.BackupDir, cfg.Backup.Keep)
	if err := saveRecipe(ctx, tclient, store, cfg.Tandoor.BackupDir, recipe, updated); err != nil {
		return err
	}

	cache.MarkOK(ctx, id)
	return nil
}

func runNormalization(ctx context.Context, feature *cleaningredients.Feature, model providers.ModelRef, recipe *tandoor.Recipe) ([]byte, []cleaningredients.Change, error) {
	onProgress := cliutil.PrintProgress()
	cleaned, err := feature.CleanRecipe(ctx, recipe, func(p cleaningredients.Progress) error {
		return onProgress(cliutil.Progress{
			Label:     recipe.Name,
			Status:    "normalizing ingredients",
			Total:     int64(p.Total),
			Completed: int64(p.Completed),
		})
	})
	if err != nil {
		return nil, nil, cliutil.TandoorUserError(cliutil.AIUserError(err, model.String()))
	}

	updated, changes, err := cleaned.Apply(recipe.JSON())
	if errors.Is(err, ai.ErrMalformedResponse) {
		return nil, nil, cliutil.ErrWithUserMessage(err, "The model's corrections didn't match the recipe. Try running the command again.")
	}
	if err != nil {
		return nil, nil, err
	}

	return updated, changes, nil
}

func sameSteps(a, b []byte) bool {
	var stepsA, stepsB any
	if json.Unmarshal([]byte(gjson.GetBytes(a, "steps").Raw), &stepsA) != nil ||
		json.Unmarshal([]byte(gjson.GetBytes(b, "steps").Raw), &stepsB) != nil {
		return false
	}

	return reflect.DeepEqual(stepsA, stepsB)
}

func printChanges(ctx context.Context, changes []cleaningredients.Change) {
	slog.DebugContext(ctx, "normalize recipe finished with changes", slog.Any("changes", changes))

	if len(changes) == 0 {
		return
	}

	fmt.Println("\nChanges:")
	for _, change := range changes {
		fmt.Println(change)
	}
}

func saveRecipe(ctx context.Context, tclient *tandoor.Client, store *backup.Store, backupDir string, recipe *tandoor.Recipe, updated []byte) error {
	entry, err := store.Save(recipe.ID, recipe.JSON())
	if err != nil {
		return cliutil.ErrWithUserMessage(err, "Could not write a backup to %s. Check that the directory is writable.", backupDir)
	}

	slog.InfoContext(ctx,
		fmt.Sprintf("Pre-patched recipe backed up to %s", entry.Path),
		slog.Int("recipe_id", recipe.ID),
		slog.String("backup_path", entry.Path),
	)

	return cliutil.TandoorUserError(tclient.Recipes.Update(ctx, recipe.ID, updated))
}
