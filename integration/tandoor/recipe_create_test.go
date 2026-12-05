//go:build integration

package tandoor_test

import (
	"encoding/json"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"

	"github.com/tidwall/gjson"
)

func (s *TandoorSuite) TestRecipeCreate() {
	unit := map[string]any{"name": s.fixtures.unit.Name}

	payload, err := json.Marshal(map[string]any{
		"name":     "mise-imported-recipe",
		"internal": true,
		"keywords": []any{},
		"steps": []map[string]any{{
			"instruction": "Cook it.",
			"ingredients": []map[string]any{
				{"amount": 1, "food": map[string]any{"name": s.fixtures.food.Name}, "unit": unit},
				{"amount": 2, "food": map[string]any{"name": "mise-imported-food"}, "unit": unit},
			},
		}},
	})
	s.Require().NoError(err)

	created, err := s.client.Recipes.Create(s.T().Context(), payload)
	s.Require().NoError(err, "tandoor rejected the create payload")
	s.Require().NotZero(created.ID)

	raw := s.getRecipe(created.ID).JSON()

	s.Run("PersistsInternal", func() {
		s.True(gjson.GetBytes(raw, "internal").Bool(), "without internal=true tandoor treats the recipe as external")
	})

	s.Run("ResolvesFoodsByName", func() {
		existing := gjson.GetBytes(raw, "steps.0.ingredients.0.food.id").Int()
		unknown := gjson.GetBytes(raw, "steps.0.ingredients.1.food.id").Int()

		s.EqualValues(s.fixtures.food.ID, existing)
		s.NotZero(unknown)
		s.NotEqual(existing, unknown)
	})
}

func (s *TandoorSuite) TestRecipeSetImage() {
	fixture := s.createRecipe(s.T().Context(), "mise-recipe-image")

	err := s.client.Recipes.SetImage(s.T().Context(), fixture.ID, s.writeTestJPEG())
	s.Require().NoError(err)

	stored := gjson.GetBytes(s.getRecipe(fixture.ID).JSON(), "image").String()
	s.True(strings.HasSuffix(stored, ".jpg"), "tandoor stored %q; the part's content type decides the extension", stored)
}

func (s *TandoorSuite) writeTestJPEG() string {
	path := filepath.Join(s.T().TempDir(), "thumbnail.jpg")
	file, err := os.Create(path)
	s.Require().NoError(err)
	defer func() { _ = file.Close() }()

	s.Require().NoError(jpeg.Encode(file, image.NewRGBA(image.Rect(0, 0, 1, 1)), nil))

	return path
}
