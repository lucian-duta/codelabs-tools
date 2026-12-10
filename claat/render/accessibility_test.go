package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/googlecodelabs/tools/claat/nodes"
	"github.com/googlecodelabs/tools/claat/types"
)

func TestGridHeaderCells(t *testing.T) {
	cell := func(s string, header bool) *nodes.GridCell {
		return &nodes.GridCell{Colspan: 1, Rowspan: 1, Header: header,
			Content: nodes.NewListNode(nodes.NewTextNode(nodes.NewTextNodeOptions{Value: s}))}
	}
	g := nodes.NewGridNode(
		[]*nodes.GridCell{cell("Element", true), cell("Purpose", true)},
		[]*nodes.GridCell{cell("h1", false), cell("Heading", false)},
	)
	var buf bytes.Buffer
	hw := &htmlWriter{w: &buf}
	hw.grid(g)
	want := "<table>\n" +
		`<tr><th scope="col" colspan="1" rowspan="1">Element</th><th scope="col" colspan="1" rowspan="1">Purpose</th></tr>` + "\n" +
		`<tr><td colspan="1" rowspan="1">h1</td><td colspan="1" rowspan="1">Heading</td></tr>` + "\n" +
		"</table>"
	if got := buf.String(); got != want {
		t.Errorf("grid:\n got %s\nwant %s", got, want)
	}
}

func TestIframeTitleUsesHost(t *testing.T) {
	var buf bytes.Buffer
	hw := &htmlWriter{w: &buf}
	hw.iframe(nodes.NewIframeNode("https://codepen.io/x/embed/y"))
	if !strings.Contains(buf.String(), `title="Embedded content from codepen.io"`) {
		t.Errorf("iframe has no descriptive title: %s", buf.String())
	}
}

func TestHTMLTemplateAccessibilityAndPrivacy(t *testing.T) {
	step := &types.Step{Title: "S", Content: nodes.NewListNode()}
	render := func(meta *types.Meta) string {
		var buf bytes.Buffer
		data := &struct{ Context }{Context{Meta: meta, Steps: []*types.Step{step}}}
		if err := Execute(&buf, "html", data); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	def := render(&types.Meta{})
	if !strings.Contains(def, `<html lang="en">`) {
		t.Error(`default page language is not "en"`)
	}
	if got := render(&types.Meta{Lang: "en-GB"}); !strings.Contains(got, `<html lang="en-GB">`) {
		t.Error("language metadata is not used for <html lang>")
	}
	if strings.Contains(def, "support.google.com/inapp") {
		t.Error("page still loads Google's in-app feedback script")
	}
	if !strings.Contains(def, `gaid="" ga4id=""`) {
		t.Error("analytics IDs should be empty by default")
	}
	for _, s := range []string{"aria-live", "aria-current", "#137333"} {
		if !strings.Contains(def, s) {
			t.Errorf("accessibility fix %q missing from template", s)
		}
	}
}

// Inline code that contains HTML must be shown as text, not inserted as markup.
func TestInlineCodeIsEscaped(t *testing.T) {
	var buf bytes.Buffer
	hw := &htmlWriter{w: &buf}
	hw.text(nodes.NewTextNode(nodes.NewTextNodeOptions{Value: `<a href="x">&`, Code: true}))
	want := "<code>&lt;a href=&#34;x&#34;&gt;&amp;</code>"
	if got := buf.String(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
