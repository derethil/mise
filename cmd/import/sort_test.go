package importcmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const unsortedPayload = `{
  "name": "Dal",
  "steps": [
    {"instruction": "Rinse the lentils.", "order": 0, "ingredients": [
      {"original_text": "1 cup lentils", "food": {"name": "lentils"}, "unit": {"name": "cup"}, "amount": 1, "note": "", "is_header": false, "no_amount": false, "order": 0},
      {"original_text": "salt", "food": {"name": "salt"}, "unit": null, "amount": 0, "note": "", "is_header": false, "no_amount": true, "order": 1}
    ]},
    {"instruction": "Season with salt.", "order": 1, "ingredients": []}
  ]
}`

func TestMergeSortedStepsTakesOnlyPlacementFromTheModel(t *testing.T) {
	response := `{
	  "name": "Renamed by the model",
	  "steps": [
	    {"instruction": "Rinse the lentils.", "ingredients": [
	      {"original_text": "1 cup lentils", "food": {"name": "lentils"}, "unit": {"name": "cup"}, "amount": 1.0, "note": "", "is_header": false, "no_amount": false, "order": 0}
	    ]},
	    {"instruction": "Season with salt.", "ingredients": [
	      {"original_text": "salt", "food": {"name": "salt"}, "unit": {"name": ""}, "amount": 0, "note": "", "is_header": false, "no_amount": true}
	    ]}
	  ]
	}`

	merged, err := mergeSortedSteps([]byte(unsortedPayload), []byte(response))

	require.NoError(t, err)
	assert.Equal(t, "Dal", gjson.GetBytes(merged, "name").String())

	salt := gjson.GetBytes(merged, "steps.1.ingredients.0")
	assert.Equal(t, "salt", salt.Get("food.name").String())
	assert.Equal(t, gjson.Null, salt.Get("unit").Type)
	assert.Equal(t, int64(0), salt.Get("order").Int())
}

func TestMergeSortedStepsRejectsUnsafeResponses(t *testing.T) {
	tests := map[string]string{
		"duplicated ingredient": `{"steps": [
		  {"instruction": "Rinse the lentils.", "ingredients": [
		    {"original_text": "1 cup lentils", "food": {"name": "lentils"}, "unit": {"name": "cup"}, "amount": 1, "no_amount": false},
		    {"original_text": "salt", "food": {"name": "salt"}, "unit": null, "amount": 0, "no_amount": true}
		  ]},
		  {"instruction": "Season with salt.", "ingredients": [
		    {"original_text": "salt", "food": {"name": "salt"}, "unit": null, "amount": 0, "no_amount": true}
		  ]}
		]}`,
		"rewritten instruction": `{"steps": [
		  {"instruction": "Wash the lentils well.", "ingredients": [
		    {"original_text": "1 cup lentils", "food": {"name": "lentils"}, "unit": {"name": "cup"}, "amount": 1, "no_amount": false},
		    {"original_text": "salt", "food": {"name": "salt"}, "unit": null, "amount": 0, "no_amount": true}
		  ]},
		  {"instruction": "Season with salt.", "ingredients": []}
		]}`,
		"dropped ingredient": `{"steps": [
		  {"instruction": "Rinse the lentils.", "ingredients": [
		    {"original_text": "1 cup lentils", "food": {"name": "lentils"}, "unit": {"name": "cup"}, "amount": 1, "no_amount": false}
		  ]},
		  {"instruction": "Season with salt.", "ingredients": []}
		]}`,
		"no steps": `{"name": "Dal"}`,
	}

	for name, response := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := mergeSortedSteps([]byte(unsortedPayload), []byte(response))

			assert.ErrorIs(t, err, errUnsafeSort)
		})
	}
}
