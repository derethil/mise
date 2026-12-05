package importcmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/derethil/mise/internal/cliutil"
	"github.com/derethil/mise/internal/tandoor"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

var errUnsafeSort = errors.New("step sort changed the recipe")

func selectSortProvider(ctx context.Context, tclient *tandoor.Client) (*tandoor.AIProvider, error) {
	provider, err := cliutil.SelectTandoorAIProvider(ctx, tclient)
	if errors.Is(err, cliutil.ErrTandoorAIUnavailable) {
		return nil, cliutil.ErrWithUserMessage(err,
			"%s To import without sorting, pass --sort-steps=false or turn off import.sort_steps.", cliutil.UserMessage(err))
	}
	if err != nil {
		return nil, err
	}

	return &provider, nil
}

func sortSteps(ctx context.Context, tclient *tandoor.Client, provider tandoor.AIProvider, payload []byte) ([]byte, error) {
	slog.InfoContext(ctx, fmt.Sprintf("Sorting ingredients into steps with %s...", provider.Name))

	response, err := tclient.Recipes.SortSteps(ctx, provider.ID, payload)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	var sorted []byte
	if err == nil {
		sorted, err = mergeSortedSteps(payload, response)
	}
	if err != nil {
		slog.DebugContext(ctx, "step sort failed", slog.Any("error", err))
		slog.WarnContext(ctx, fmt.Sprintf("Could not sort ingredients into steps, so they all stay on step 1: %s", sortFailureMessage(err)))
		return payload, nil
	}

	return sorted, nil
}

func sortFailureMessage(err error) string {
	switch {
	case errors.Is(err, errUnsafeSort):
		return err.Error()
	case errors.Is(err, tandoor.ErrTandoorNotFound):
		return "this Tandoor version has no AI step sort (it needs 2.6.15 or newer)"
	default:
		return "Tandoor's AI step sort failed. Run with -v for details"
	}
}

func mergeSortedSteps(original, response []byte) ([]byte, error) {
	originalSteps := gjson.GetBytes(original, "steps")
	sortedSteps := gjson.GetBytes(response, "steps")

	if !sortedSteps.IsArray() || len(sortedSteps.Array()) == 0 {
		return nil, fmt.Errorf("%w: the response has no steps", errUnsafeSort)
	}

	if !slices.Equal(instructionWords(originalSteps), instructionWords(sortedSteps)) {
		return nil, fmt.Errorf("%w: step instructions were rewritten", errUnsafeSort)
	}

	unplaced := ingredientsByKey(originalSteps)
	var steps []map[string]any

	for _, step := range sortedSteps.Array() {
		instruction := step.Get("instruction").String()

		ingredients, err := placeIngredients(step.Get("ingredients"), unplaced)
		if err != nil {
			return nil, err
		}

		if strings.TrimSpace(instruction) == "" && len(ingredients) == 0 {
			continue
		}

		steps = append(steps, map[string]any{
			"instruction": instruction,
			"order":       len(steps),
			"ingredients": ingredients,
		})
	}

	for _, remaining := range unplaced {
		if len(remaining) > 0 {
			return nil, fmt.Errorf("%w: ingredients were dropped", errUnsafeSort)
		}
	}

	merged, err := sjson.SetBytes(original, "steps", steps)
	if err != nil {
		return nil, err
	}

	var pretty bytes.Buffer
	if err := json.Indent(&pretty, merged, "", "  "); err != nil {
		return nil, err
	}

	return pretty.Bytes(), nil
}

func ingredientsByKey(steps gjson.Result) map[string][]string {
	byKey := map[string][]string{}

	steps.ForEach(func(_, step gjson.Result) bool {
		step.Get("ingredients").ForEach(func(_, ingredient gjson.Result) bool {
			key := ingredientKey(ingredient)
			byKey[key] = append(byKey[key], ingredient.Raw)
			return true
		})
		return true
	})

	return byKey
}

func placeIngredients(sorted gjson.Result, unplaced map[string][]string) ([]json.RawMessage, error) {
	placed := []json.RawMessage{}

	for _, ingredient := range sorted.Array() {
		key := ingredientKey(ingredient)

		matches := unplaced[key]
		if len(matches) == 0 {
			return nil, fmt.Errorf("%w: ingredients were changed or duplicated", errUnsafeSort)
		}
		unplaced[key] = matches[1:]

		original, err := sjson.Set(matches[0], "order", len(placed))
		if err != nil {
			return nil, err
		}

		placed = append(placed, json.RawMessage(original))
	}

	return placed, nil
}

func ingredientKey(ingredient gjson.Result) string {
	return fmt.Sprintf("%q|%q|%q|%q|%g|%t|%t",
		ingredient.Get("original_text").String(),
		ingredient.Get("food.name").String(),
		ingredient.Get("unit.name").String(),
		ingredient.Get("note").String(),
		ingredient.Get("amount").Float(),
		ingredient.Get("is_header").Bool(),
		ingredient.Get("no_amount").Bool(),
	)
}

func instructionWords(steps gjson.Result) []string {
	var words []string

	steps.ForEach(func(_, step gjson.Result) bool {
		words = append(words, strings.Fields(step.Get("instruction").String())...)
		return true
	})

	return words
}
