package table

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

func TestTable(t *testing.T) {
	out := render(t, Table(), templ.Raw("<tr></tr>"))
	if !strings.Contains(out, "<table") {
		t.Fatalf("expected table element in output: %s", out)
	}
	if !strings.Contains(out, "<tr></tr>") {
		t.Fatalf("expected children in output: %s", out)
	}
}

func TestTableSections(t *testing.T) {
	out := render(t, Header(), templ.Raw("<th>h</th>"))
	if !strings.Contains(out, "<thead") || !strings.Contains(out, "<th>h</th>") {
		t.Fatalf("unexpected header output: %s", out)
	}

	out = render(t, Body(), templ.Raw("<td>d</td>"))
	if !strings.Contains(out, "<tbody") || !strings.Contains(out, "<td>d</td>") {
		t.Fatalf("unexpected body output: %s", out)
	}

	out = render(t, Footer(ui.Class("extra")), templ.Raw("<td>f</td>"))
	if !strings.Contains(out, "<tfoot") || !strings.Contains(out, "<td>f</td>") {
		t.Fatalf("unexpected footer output: %s", out)
	}
	if !strings.Contains(out, "extra") {
		t.Fatalf("expected footer attributes in output: %s", out)
	}
}

func TestTableCellAttrs(t *testing.T) {
	td := Td()
	if got := td["class"]; got != tdBaseClass {
		t.Fatalf("td class = %q; want %q", got, tdBaseClass)
	}

	th := Th(ui.Class("extra"))
	if got := th["class"]; got != thBaseClass+" extra" {
		t.Fatalf("th class = %q; want %q", got, thBaseClass+" extra")
	}
}
