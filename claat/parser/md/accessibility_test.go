package md

import (
	"bytes"
	"strings"
	"testing"

	"github.com/googlecodelabs/tools/claat/nodes"
	"github.com/googlecodelabs/tools/claat/parser"
)

func parseA11yDoc(t *testing.T, body string) []nodes.Node {
	t.Helper()
	doc := "id: a11y\nlanguage: en-GB\n\n# Title\n\n## Step\n\n" + body
	p := &Parser{}
	c, err := p.Parse(strings.NewReader(doc), *parser.NewOptions())
	if err != nil {
		t.Fatal(err)
	}
	if c.Lang != "en-GB" {
		t.Errorf("Lang = %q, want %q", c.Lang, "en-GB")
	}
	if len(c.Steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(c.Steps))
	}
	return c.Steps[0].Content.Nodes
}

// In-step headings must start at level 3: the step title is rendered as <h2>.
func TestHeadingLevels(t *testing.T) {
	nn := parseA11yDoc(t, "### Sub\n\n#### Subsub\n")
	var levels []int
	for _, n := range nn {
		if h, ok := n.(*nodes.HeaderNode); ok {
			levels = append(levels, h.Level)
		}
	}
	if len(levels) != 2 || levels[0] != 3 || levels[1] != 4 {
		t.Errorf("heading levels = %v, want [3 4]", levels)
	}
}

// Markdown table header rows must become header cells.
func TestTableHeaderCells(t *testing.T) {
	nn := parseA11yDoc(t, "| A | B |\n|---|---|\n| 1 | 2 |\n")
	var g *nodes.GridNode
	for _, n := range nn {
		if gn, ok := n.(*nodes.GridNode); ok {
			g = gn
		}
	}
	if g == nil || len(g.Rows) != 2 {
		t.Fatalf("want a 2-row table, got %#v", g)
	}
	for _, c := range g.Rows[0] {
		if !c.Header {
			t.Error("first row cell is not a header cell")
		}
	}
	for _, c := range g.Rows[1] {
		if c.Header {
			t.Error("body row cell is marked as a header cell")
		}
	}
}

// The documented multi-line <button> form must produce a button link, not raw text.
func TestMultilineButton(t *testing.T) {
	for name, src := range map[string]string{
		"multi-line": "<button>\n  [Download starter](https://example.com/s.zip)\n</button>\n",
		"one-line":   "<button>[Download starter](https://example.com/s.zip)</button>\n",
	} {
		t.Run(name, func(t *testing.T) {
			nn := parseA11yDoc(t, src)
			var found bool
			var walk func(n nodes.Node)
			walk = func(n nodes.Node) {
				switch v := n.(type) {
				case *nodes.URLNode:
					for _, c := range v.Content.Nodes {
						if b, ok := c.(*nodes.ButtonNode); ok && b.Download {
							found = true
						}
					}
				case *nodes.ListNode:
					for _, c := range v.Nodes {
						walk(c)
					}
				}
			}
			for _, n := range nn {
				walk(n)
			}
			if !found {
				t.Errorf("no download button found in %#v", nn)
			}
		})
	}
}

func TestMultilineButtonRegexpLeavesOtherHTMLAlone(t *testing.T) {
	in := []byte("<button>\n  plain text\n</button>\n")
	if out := multilineButtonRegexp.ReplaceAll(in, []byte("$1<button>$2</button>")); !bytes.Equal(in, out) {
		t.Errorf("unexpected rewrite: %q", out)
	}
}

// The documented "Positive\n: text" info box syntax needs goldmark's definition lists.
func TestInfoboxDefinitionListSyntax(t *testing.T) {
	nn := parseA11yDoc(t, "Positive\n: A tip.\n\nNegative\n: A warning.\n")
	var kinds []nodes.InfoboxKind
	for _, n := range nn {
		if ib, ok := n.(*nodes.InfoboxNode); ok {
			kinds = append(kinds, ib.Kind)
		}
	}
	if len(kinds) != 2 || kinds[0] != nodes.InfoboxPositive || kinds[1] != nodes.InfoboxNegative {
		t.Errorf("info boxes = %v, want [positive negative]", kinds)
	}
}
