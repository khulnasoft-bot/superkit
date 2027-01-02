package card

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/khulnasoft/superkit/ui"
)

func render(t *testing.T, c templ.Component, children ...templ.Component) string {
	t.Helper()
	ctx := context.Background()
	for _, child := range children {
		ctx = templ.WithChildren(ctx, child)
	}
	var buf bytes.Buffer
	if err := c.Render(ctx, &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return buf.String()
}

func TestCard(t *testing.T) {
	out := render(t, Card(), templ.Raw("<p>hello</p>"))
	if !strings.Contains(out, cardBaseClass) {
		t.Fatalf("expected base class in output: %s", out)
	}
	if !strings.Contains(out, "<p>hello</p>") {
		t.Fatalf("expected children in output: %s", out)
	}
}

func TestCardWithOptions(t *testing.T) {
	out := render(t, Card(ui.Class("extra")))
	if !strings.Contains(out, cardBaseClass+" extra") {
		t.Fatalf("expected merged class in output: %s", out)
	}
}

func TestCardSections(t *testing.T) {
	for name, c := range map[string]templ.Component{
		"header":  Header(),
		"content": Content(),
		"footer":  Footer(),
	} {
		out := render(t, c, templ.Raw("x"))
		if !strings.Contains(out, "x") {
			t.Fatalf("%s: expected children in output: %s", name, out)
		}
	}
}
