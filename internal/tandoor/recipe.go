package tandoor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"

	"github.com/tidwall/gjson"
)

type RecipeService struct{ ResourceService[*Recipe] }

type Recipe struct {
	ID   int
	Name string

	raw []byte
}

func (r *Recipe) UnmarshalJSON(data []byte) error {
	parsed, err := parseRecipe(bytes.Clone(data))
	if err != nil {
		return err
	}

	*r = *parsed
	return nil
}

func (r *Recipe) JSON() []byte {
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, r.raw, "", "    "); err != nil {
		return r.raw
	}
	return pretty.Bytes()
}

func (s *RecipeService) Get(ctx context.Context, id int) (*Recipe, error) {
	body, err := s.client.Request(ctx, http.MethodGet, fmt.Sprintf("recipe/%d/", id), nil)
	if err != nil {
		return nil, err
	}

	return parseRecipe(body)
}

func (s *RecipeService) GetAllRecipeIDs(ctx context.Context) ([]int, error) {
	type recipeStub struct {
		ID int `json:"id"`
	}

	endpoint := constructURL("recipe/", map[string]string{"page_size": "100"})
	stubs, err := RequestAllPages[recipeStub](ctx, s.client, endpoint)
	if err != nil {
		return nil, err
	}

	ids := make([]int, len(stubs))
	for i, stub := range stubs {
		ids[i] = stub.ID
	}

	return ids, nil
}

func (s *RecipeService) Update(ctx context.Context, id int, raw []byte) error {
	recipe, err := parseRecipe(raw)
	if err != nil {
		return fmt.Errorf("cannot update recipe %d: %w", id, err)
	}

	_, err = s.client.Request(ctx, http.MethodPut, fmt.Sprintf("recipe/%d/", id), recipe.JSON())
	return err
}

func (s *RecipeService) SortSteps(ctx context.Context, providerID int, payload []byte) ([]byte, error) {
	endpoint := constructURL("ai-step-sort/", map[string]string{"provider": strconv.Itoa(providerID)})

	body, err := s.client.requestWithTimeout(ctx, aiTimeout, http.MethodPost, endpoint, payload)
	if err != nil {
		return nil, err
	}

	if !gjson.ValidBytes(body) {
		return nil, fmt.Errorf("%w: step sort returned invalid JSON", ErrTandoorRequestFailed)
	}

	return body, nil
}

func (s *RecipeService) SetImage(ctx context.Context, id int, path string) error {
	image, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read recipe image: %w", err)
	}

	var form bytes.Buffer
	writer := multipart.NewWriter(&form)

	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image"; filename=%q`, filepath.Base(path)))
	header.Set("Content-Type", http.DetectContentType(image))

	part, err := writer.CreatePart(header)
	if err != nil {
		return err
	}
	if _, err := part.Write(image); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	url := fmt.Sprintf("%s/recipe/%d/image/", s.client.baseURL, id)
	logBody := fmt.Sprintf("<multipart image %s, %d bytes>", filepath.Base(path), len(image))

	body, err := s.client.send(ctx, s.client.timeout, http.MethodPut, url, form.Bytes(), writer.FormDataContentType(), logBody)
	if err != nil {
		return err
	}

	if saved := gjson.GetBytes(body, "image"); !saved.Exists() || saved.Type == gjson.Null {
		return fmt.Errorf("%w: tandoor did not save the image for recipe %d", ErrTandoorRequestFailed, id)
	}

	return nil
}

func parseRecipe(raw []byte) (*Recipe, error) {
	if !gjson.ValidBytes(raw) {
		return nil, fmt.Errorf("invalid recipe JSON")
	}

	id := gjson.GetBytes(raw, "id")
	if !id.Exists() {
		return nil, fmt.Errorf("recipe is missing an id")
	}

	name := gjson.GetBytes(raw, "name")

	return &Recipe{ID: int(id.Int()), Name: name.String(), raw: raw}, nil
}
