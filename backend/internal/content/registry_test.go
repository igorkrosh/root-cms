package content

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"root-cms/internal/page"
)

func TestComponentsExposeSchemasAndExamples(t *testing.T) {
	registry := NewRegistry()

	components := registry.Components()
	if len(components) != 2 {
		t.Fatalf("components = %d, want 2", len(components))
	}

	types := map[string]bool{}
	for _, component := range components {
		types[component.Type] = true
		if len(component.Schema) == 0 {
			t.Errorf("%s has an empty schema", component.Type)
		}
		if len(component.Example) == 0 {
			t.Errorf("%s has an empty example", component.Type)
		}
	}

	if !types["hero"] || !types["rich_text"] {
		t.Fatalf("types = %v, want hero and rich_text", types)
	}
}

func TestValidateFillsMissingBlockID(t *testing.T) {
	registry := NewRegistry()

	blocks, problems, err := registry.Validate(context.Background(), uuid.New(), []page.Block{{
		Type:  "hero",
		Props: map[string]any{"heading": "Hi"},
	}})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %+v, want none", problems)
	}
	if len(blocks) != 1 || blocks[0].ID == "" {
		t.Fatalf("blocks = %+v, want a generated id", blocks)
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	registry := NewRegistry()

	_, problems, err := registry.Validate(context.Background(), uuid.New(), []page.Block{
		{ID: "same", Type: "hero", Props: map[string]any{"heading": ""}},
		{ID: "same", Type: "nope", Props: map[string]any{}},
		{ID: "third", Type: "hero", Props: map[string]any{"heading": "Ok", "typo": true}},
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	if len(problems) != 4 {
		t.Fatalf("problems = %d (%+v), want 4", len(problems), problems)
	}

	wantPointers := map[string]bool{
		"/blocks/1/id":            true,
		"/blocks/0/props/heading": true,
		"/blocks/1/type":          true,
		"/blocks/2/props":         true,
	}
	for _, problem := range problems {
		if !wantPointers[problem.Pointer] {
			t.Errorf("unexpected problem pointer %q (%s)", problem.Pointer, problem.Message)
		}
	}
}

func TestValidateSanitizesRichText(t *testing.T) {
	registry := NewRegistry()

	blocks, problems, err := registry.Validate(context.Background(), uuid.New(), []page.Block{{
		ID:   "text",
		Type: "rich_text",
		Props: map[string]any{
			"html": `<p onclick="alert(1)">ok</p><script>alert(1)</script>`,
		},
	}})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %+v, want none", problems)
	}

	html, _ := blocks[0].Props["html"].(string)
	if strings.Contains(html, "<script>") || strings.Contains(html, "onclick") {
		t.Fatalf("sanitized html = %q, want no script or handler", html)
	}
	if !strings.Contains(html, "<p>ok</p>") {
		t.Errorf("sanitized html = %q, want the safe paragraph", html)
	}
}

func TestValidateNormalizesBlockLabel(t *testing.T) {
	registry := NewRegistry()

	blocks, problems, err := registry.Validate(context.Background(), uuid.New(), []page.Block{{
		ID:    "hero",
		Type:  "hero",
		Label: "  Intro  ",
		Props: map[string]any{"heading": "Hi"},
	}})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems = %+v, want none", problems)
	}
	if blocks[0].Label != "Intro" {
		t.Errorf("label = %q, want Intro", blocks[0].Label)
	}
}

func TestValidateRejectsLongBlockLabel(t *testing.T) {
	registry := NewRegistry()

	_, problems, err := registry.Validate(context.Background(), uuid.New(), []page.Block{{
		ID:    "hero",
		Type:  "hero",
		Label: strings.Repeat("x", maxBlockLabelLength+1),
		Props: map[string]any{"heading": "Hi"},
	}})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if len(problems) != 1 || problems[0].Pointer != "/blocks/0/label" {
		t.Fatalf("problems = %+v, want one on /blocks/0/label", problems)
	}
}
