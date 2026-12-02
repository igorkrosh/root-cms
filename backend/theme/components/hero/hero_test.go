package hero

import (
	"bytes"
	"context"
	"testing"
)

func TestHeroRenders(t *testing.T) {
	var output bytes.Buffer

	err := Hero(Props{Heading: "Hi", Subheading: "There", Align: "center"}).
		Render(context.Background(), &output)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	want := `<section class="hero hero--center"><h1 class="hero__heading">Hi</h1><p class="hero__subheading">There</p></section>`
	if output.String() != want {
		t.Errorf("output = %q, want %q", output.String(), want)
	}
}

func TestValidateRequiresHeading(t *testing.T) {
	problems := Validate(&Props{Heading: "  "})
	if len(problems) != 1 || problems[0].Path != "/heading" {
		t.Fatalf("problems = %+v, want one on /heading", problems)
	}
}

func TestValidateRejectsUnknownAlignment(t *testing.T) {
	problems := Validate(&Props{Heading: "Hi", Align: "wide"})
	if len(problems) != 1 || problems[0].Path != "/align" {
		t.Fatalf("problems = %+v, want one on /align", problems)
	}
}
