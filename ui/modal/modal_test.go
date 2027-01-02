package modal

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

func testTrigger(t *testing.T) templ.Component {
	t.Helper()
	return templ.Raw(render(t, Trigger(), templ.Raw(`<button id="open">open</button>`)))
}

func TestModal(t *testing.T) {
	out := render(t, Modal(testTrigger(t)), templ.Raw("<p>body</p>"))
	for _, want := range []string{`x-data="{ modalOpen: false }"`, "x-teleport", "modalOpen", "<p>body</p>", `id="open"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output: %s", want, out)
		}
	}
}

func TestModalTriggerPlacement(t *testing.T) {
	out := render(t, Modal(testTrigger(t)), templ.Raw("<p>body</p>"))
	triggerIdx := strings.Index(out, `id="open"`)
	panelIdx := strings.Index(out, "x-teleport")
	if triggerIdx == -1 || panelIdx == -1 {
		t.Fatalf("expected trigger and teleport panel in output: %s", out)
	}
	if triggerIdx > panelIdx {
		t.Fatalf("trigger must render outside the teleported panel: %s", out)
	}
}

func TestModalWithOptions(t *testing.T) {
	out := render(t, Modal(testTrigger(t), ui.Class("custom-panel")))
	if !strings.Contains(out, "custom-panel") {
		t.Fatalf("expected custom class in output: %s", out)
	}
}

func TestModalSections(t *testing.T) {
	header := render(t, Header(), templ.Raw("Title"))
	if !strings.Contains(header, "Title") || !strings.Contains(header, "modalOpen=false") {
		t.Fatalf("unexpected header output: %s", header)
	}

	content := render(t, Content(), templ.Raw("body"))
	if !strings.Contains(content, "body") {
		t.Fatalf("unexpected content output: %s", content)
	}

	trigger := render(t, Trigger(), templ.Raw("<button>open</button>"))
	if !strings.Contains(trigger, "modalOpen=true") || !strings.Contains(trigger, "<button>open</button>") {
		t.Fatalf("unexpected trigger output: %s", trigger)
	}

	footer := render(t, Footer(ui.Class("extra")), templ.Raw("actions"))
	if !strings.Contains(footer, "actions") || !strings.Contains(footer, "extra") {
		t.Fatalf("unexpected footer output: %s", footer)
	}
}
