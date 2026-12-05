// Package importcmd implements mise's "import" command
package importcmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/derethil/mise/internal/ai"
	"github.com/derethil/mise/internal/ai/features/assign-keywords"
	"github.com/derethil/mise/internal/ai/features/clean-ingredients"
	"github.com/derethil/mise/internal/ai/features/draft-recipe"
	"github.com/derethil/mise/internal/cliutil"
	"github.com/derethil/mise/internal/config"
	"github.com/derethil/mise/internal/config/section"
	"github.com/derethil/mise/internal/tandoor"
	"github.com/derethil/mise/internal/video"
	"github.com/derethil/mise/internal/whisper"
	"github.com/urfave/cli/v3"
)

const (
	flagCookiesFile        = "cookies-file"
	flagCookiesFromBrowser = "cookies-from-browser"
	flagDryRun             = "dry-run"
)

var Command = &cli.Command{
	Name:     "import",
	Usage:    "Import a recipe from various social media video sources",
	Metadata: cliutil.GlobalFlagMetadata(cliutil.ProviderOptions, cliutil.TandoorOptions),
	Arguments: []cli.Argument{
		&cli.StringArg{
			Name:     "url",
			Required: true,
		},
	},
	Flags: append([]cli.Flag{
		&cli.BoolFlag{
			Name:     flagDryRun,
			Usage:    "Run the whole import and print the recipe it would create, without creating it",
			Category: "ACTION OPTIONS",
		},
	}, config.FlagsForCommand("import")...),
	ArgValidator: func(ctx context.Context, cmd *cli.Command) error {
		validators := []func(*cli.Command) error{
			validateUrl,
			validateCookiesFromFile,
			validateExclusiveCookies,
		}

		for _, validator := range validators {
			if err := validator(cmd); err != nil {
				return err
			}
		}

		return nil
	},
	Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
		configPath := cliutil.ResolveFlag(cmd, cliutil.GlobalFlagConfig, config.DefaultConfigPath())
		cfg, err := config.Load(cmd, configPath)
		if err != nil {
			return ctx, err
		}

		return config.NewContext(ctx, cfg), nil
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		if !whisper.Available {
			return cliutil.ErrWithUserMessage(whisper.ErrUnavailable,
				"This build of mise does not include transcription support. Build with -tags=whisper to enable it.")
		}

		cfg := config.FromContext(ctx)

		extraction, err := video.Probe(ctx, cmd.StringArg("url"), cfg.Extract, progressPrinter())
		if err != nil {
			return cliutil.VideoUserError(err)
		}

		slog.InfoContext(ctx, fmt.Sprintf("Running import for video: %s", extraction.Source.Title))

		tclient := tandoor.FromConfig(cfg)

		client, model, cancelOllama, err := cliutil.LoadClient(ctx, cmd, section.ModelLarge, ai.Deps{Tandoor: tclient})
		if err != nil {
			return cliutil.AIUserError(err, model.String())
		}
		defer cancelOllama()

		drafter, err := ai.FeatureOf[*draftrecipe.Feature](client)
		if err != nil {
			return cliutil.AIUserError(err, model.String())
		}

		cleaner, err := ai.FeatureOf[*cleaningredients.Feature](client)
		if err != nil {
			return cliutil.AIUserError(err, model.String())
		}

		tagger, err := ai.FeatureOf[*assignkeywords.Feature](client)
		if err != nil {
			return cliutil.AIUserError(err, model.String())
		}

		if cfg.Import.AssignKeywords {
			if tagger.Schema, err = ensureKeywordSchema(cfg.Keywords.SchemaFile); err != nil {
				return err
			}
		}

		var sortProvider *tandoor.AIProvider
		if cfg.Import.SortSteps {
			if sortProvider, err = selectSortProvider(ctx, tclient); err != nil {
				return err
			}
		}

		media, err := extraction.Extract(ctx)
		if err != nil {
			return cliutil.VideoUserError(err)
		}

		transcript, err := transcribe(ctx, cfg, *media)
		if errors.Is(err, whisper.ErrPullDeclined) {
			return nil
		}
		if err != nil {
			return err
		}

		fmt.Printf("\n")

		recipe, err := draftRecipe(ctx, drafter, model.String(), *media, transcript)
		if err != nil {
			return err
		}

		ingredients, err := cleanIngredients(ctx, cleaner, model.String(), recipe)
		if err != nil {
			return err
		}

		payload, err := buildPayload(recipe, ingredients, media.Source.URL)
		if err != nil {
			return err
		}

		if sortProvider != nil {
			if payload, err = cliutil.SortSteps(ctx, tclient, *sortProvider, payload); err != nil {
				return err
			}
		}

		if cmd.Bool(flagDryRun) {
			fmt.Println(string(payload))
			slog.InfoContext(ctx, "Dry run complete. No recipe was created.")
			return nil
		}

		slog.DebugContext(ctx, "recipe create payload", slog.String("payload", string(payload)))

		created, err := createRecipe(ctx, tclient, payload, *media)
		if err != nil {
			return err
		}

		if cfg.Import.AssignKeywords {
			if err := assignKeywords(ctx, tclient, tagger, model.String(), cfg, created.ID); err != nil {
				slog.WarnContext(ctx, fmt.Sprintf("Could not assign keywords to recipe %d: %s", created.ID, cliutil.UserMessage(err)))
			}
		}

		warnUnclearWords(ctx, recipe, created.ID)

		return nil
	},
}

func progressPrinter() video.ProgressFunc {
	printProgress := cliutil.PrintProgress()

	return func(p video.Progress) {
		_ = printProgress(cliutil.Progress{
			Label:     "yt-dlp",
			Status:    p.Status,
			Total:     p.Total,
			Completed: p.Completed,
		})
	}
}

func selectSortProvider(ctx context.Context, tclient *tandoor.Client) (*tandoor.AIProvider, error) {
	provider, err := cliutil.SelectTandoorAIProvider(ctx, tclient)
	if errors.Is(err, cliutil.ErrTandoorAIUnavailable) {
		return nil, cliutil.ErrWithUserMessage(err,
			"%s To import without sorting, pass --sort=false or turn off import.sort_steps.", cliutil.UserMessage(err))
	}
	if err != nil {
		return nil, err
	}

	return &provider, nil
}
