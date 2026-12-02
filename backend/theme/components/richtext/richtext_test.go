package richtext

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRenderSanitizesMarkup(t *testing.T) {
	component, err := Render(&Props{
		HTML: `<p onclick="alert(1)">ok</p><script>alert(1)</script>`,
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	var output bytes.Buffer
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("component.Render() error = %v", err)
	}

	html := output.String()
	if strings.Contains(html, "<script>") || strings.Contains(html, "onclick") {
		t.Fatalf("unsafe markup reached the output: %q", html)
	}
	if !strings.Contains(html, "<p>ok</p>") {
		t.Errorf("safe markup is missing: %q", html)
	}
}

func TestValidateSanitizesInPlace(t *testing.T) {
	props := &Props{HTML: `<div><a href="javascript:alert(1)">x</a></div>`}
	if problems := Validate(props); len(problems) != 0 {
		t.Fatalf("problems = %+v, want none", problems)
	}
	if strings.Contains(props.HTML, "javascript:") {
		t.Errorf("javascript URL survived: %q", props.HTML)
	}
}
