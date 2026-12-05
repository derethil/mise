package draftrecipe

import (
	"context"
	"fmt"
	"strings"

	"github.com/derethil/mise/internal/ai"
	"github.com/derethil/mise/internal/ai/providers"
	genai "github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

func init() {
	ai.RegisterFeature(func() ai.Feature { return &Feature{} })
}

const draftMaxAttempts = 2

var draftRecipeConfig = providers.GenerateConfig{
	Temperature: new(0.2),
	Reasoning:   new(false),
}

type DraftRecipeInput struct {
	Uploader    string `json:"uploader" jsonschema_description:"The name of the user who uploaded this recipe video."`
	Description string `json:"description" jsonschema_description:"The video's caption. May be empty or unrelated, but often contains the full ingredient list and/or instructions."`
	Transcript  string `json:"transcript" jsonschema_description:"Automatic transcript of the video's speech. Ingredient names may be misheard. Prefer the description's spelling when the two disagree and correct obvious mishearings."`
}

type DraftedRecipe struct {
	RejectionReason string   `json:"rejection_reason" jsonschema_description:"Empty if the video contains a recipe. Otherwise, a short explanation of why it doesn't (e.g. a restaurant review, or the dish is shown but never explained)."`
	IsRecipe        bool     `json:"is_recipe" jsonschema_description:"Whether the video contains a recipe that can be written down."`
	Name            string   `json:"name" jsonschema_description:"The dish's name, e.g. \"Gochujang Chicken Thighs\". Not the video caption."`
	Description     string   `json:"description" jsonschema_description:"One or two sentences describing the dish. No hashtags or calls to action."`
	Servings        int      `json:"servings" jsonschema_description:"Servings the video states. 0 if it doesn't say; never estimate."`
	WorkingTime     int      `json:"working_time" jsonschema_description:"Active prep and cooking minutes the video states. 0 if it doesn't say; never estimate."`
	WaitingTime     int      `json:"waiting_time" jsonschema_description:"Passive minutes the video states (resting, marinating, baking). 0 if it doesn't say; never estimate."`
	Ingredients     []string `json:"ingredients" jsonschema_description:"One ingredient per element, written as a normal recipe line, e.g. \"2 tbsp gochujang, divided\". Leave out the quantity if the video doesn't state one; never invent it."`
	Steps           []string `json:"steps" jsonschema_description:"The method, one step per element, in order, written as clear instructions."`
	UnclearWords    []string `json:"unclear_words" jsonschema_description:"Words from the transcript you could not confidently identify, exactly as transcribed. Empty if there are none."`
}

type Feature struct {
	opts   []genai.PromptExecuteOption
	prompt *genai.DataPrompt[DraftRecipeInput, DraftedRecipe]
	flow   *core.Flow[DraftRecipeInput, DraftedRecipe, struct{}]
}

func (f *Feature) Register(r ai.Registry) error {
	genkit.DefineSchemaFor[DraftRecipeInput](r.Genkit)
	genkit.DefineSchemaFor[DraftedRecipe](r.Genkit)

	f.prompt = genkit.LookupDataPrompt[DraftRecipeInput, DraftedRecipe](r.Genkit, "draft-recipe/draft_recipe")
	if f.prompt == nil {
		return fmt.Errorf("%w: draft_recipe", ai.ErrPromptNotFound)
	}

	f.opts = r.PromptOptions(draftRecipeConfig)
	f.flow = genkit.DefineFlow(r.Genkit, "draftRecipe", f.draft)

	return nil
}

func (f *Feature) DraftRecipe(ctx context.Context, input DraftRecipeInput) (DraftedRecipe, error) {
	return f.flow.Run(ctx, input)
}

func (f *Feature) draft(ctx context.Context, input DraftRecipeInput) (DraftedRecipe, error) {
	var recipe DraftedRecipe
	var err error

	for attempt := 1; attempt <= draftMaxAttempts; attempt++ {
		recipe, _, err = f.prompt.Execute(ctx, input, f.opts...)
		if err == nil {
			recipe, err = normalize(recipe)
		}
		if err == nil {
			break
		}
	}
	if err != nil {
		return DraftedRecipe{}, fmt.Errorf("draftRecipe: %w", err)
	}

	return recipe, nil
}

func normalize(recipe DraftedRecipe) (DraftedRecipe, error) {
	if !recipe.IsRecipe {
		reason := strings.TrimSpace(recipe.RejectionReason)

		if reason == "" && len(nonEmpty(recipe.Ingredients)) > 0 {
			return DraftedRecipe{}, fmt.Errorf("%w: rejected without a reason but returned a recipe", ai.ErrMalformedResponse)
		}

		if reason == "" {
			reason = "no reason given"
		}

		return DraftedRecipe{RejectionReason: reason}, nil
	}

	recipe.RejectionReason = ""
	recipe.Name = strings.TrimSpace(recipe.Name)
	recipe.Description = strings.TrimSpace(recipe.Description)
	recipe.Servings = max(recipe.Servings, 0)
	recipe.WorkingTime = max(recipe.WorkingTime, 0)
	recipe.WaitingTime = max(recipe.WaitingTime, 0)
	recipe.Ingredients = nonEmpty(recipe.Ingredients)
	recipe.Steps = nonEmpty(recipe.Steps)
	recipe.UnclearWords = nonEmpty(recipe.UnclearWords)

	if recipe.Name == "" || len(recipe.Ingredients) == 0 {
		return DraftedRecipe{}, fmt.Errorf("%w: a recipe needs a name and at least one ingredient", ai.ErrMalformedResponse)
	}

	return recipe, nil
}

func nonEmpty(lines []string) []string {
	kept := make([]string, 0, len(lines))

	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			kept = append(kept, line)
		}
	}

	return kept
}
