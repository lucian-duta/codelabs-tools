# Codelabs tools: University of East London fork

This is a maintained fork of [googlecodelabs/tools](https://github.com/googlecodelabs/tools),
which Google archived in 2025. It is used to publish lab activities for UEL modules
(starting with CN4003 Web Technologies) as step-by-step codelabs.

Only `claat`, the command-line tool that turns a Markdown file into a codelab web page,
is supported in this fork. The legacy `site/` landing-page generator (gulp, bower,
Polymer, node-sass) does not build on current Node.js and is not used.

## What changed from upstream

### Privacy (UK GDPR / PECR)
- **No analytics by default.** Upstream injected Google's own Google Analytics ID
  (`UA-49880327-14`) into every exported page, so student page views were reported to
  Google and cookies were set without consent. The default is now empty, and with no ID
  the analytics script is never loaded. Offline exports no longer load
  `analytics.js` unless an ID is given.
- **No Google in-app feedback script.** Upstream loaded `support.google.com/inapp/api.js`,
  which made "Report a mistake" open Google's own feedback form. It now always uses the
  lab's own `feedback link`.

### Accessibility (WCAG 2.2 AA)
Checked with axe-core 4.14 (0 violations across all steps of a representative lab) plus
manual keyboard and screen-reader-semantics checks.

| Fix | WCAG |
|---|---|
| `<html lang>` set (default `en`, override with `language:` metadata) | 3.1.1 |
| Markdown table header rows render as `<th scope="col">` | 1.3.1 |
| In-step headings start at `<h3>` (the step title is the `<h2>`) | 1.3.1 |
| Landmarks: banner, navigation ("Codelab steps"), main; info boxes exposed as notes | 1.3.1 |
| Contrast: step list, "Report a mistake", download/Done buttons, syntax highlighting | 1.4.3 |
| Material icon ligatures hidden from screen readers; icon-only links named | 1.1.1, 4.1.2 |
| Step change announced ("Step 2 of 5: …") and focus moved to the step heading | 4.1.3, 2.4.3 |
| Current step marked with `aria-current="step"` | 1.3.1 |
| Code blocks keyboard-focusable so long lines can be scrolled | 2.1.1 |
| Embedded YouTube and iframe content has a `title` | 4.1.2 |

The CSS and script fixes live in `claat/render/template.html`, so exported pages still
load the shared UI files from Google's CDN.

### Other
- Go dependencies updated (`golang.org/x/net`, `goldmark`, `oauth2`, …); module now
  targets Go 1.26.
- The documented multi-line `<button>` syntax for download buttons now works.
- The documented `Positive` / `: text` info box syntax now works (Markdown definition
  lists were not enabled upstream).
- `language` metadata field added.
- Inline code is HTML-escaped. Upstream wrote it into the page unescaped, so `` `<h1>` ``
  in a lab became a real heading and could break the page layout.
- CI runs on `main`; tagged releases (`v*`) publish claat binaries for macOS (Apple
  Silicon and Intel), Windows and Linux.

## Using it

### Get claat
Download the binary for your platform from the
[Releases](https://github.com/lucian-duta/codelabs-tools/releases) page and check it
against `SHA256SUMS`. Releases are created as drafts, visible only to people with write
access to this repository, until someone publishes them. On macOS you may need to run `xattr -d com.apple.quarantine claat-darwin-arm64`
once.

Or build from source (Go 1.26+):

```sh
cd claat
go build -o claat .
```

Note: the Go module path is still `github.com/googlecodelabs/tools/claat`, so
`go install github.com/lucian-duta/...` does not work; use a release or build from a clone.

### Write a lab
Start from [`templates/uel-lab-template.md`](templates/uel-lab-template.md). The full
Markdown syntax is in [`claat/parser/md/README.md`](claat/parser/md/README.md).

### Export it

```sh
claat export my-lab.md          # writes ./<lab-id>/index.html
claat serve                     # preview at http://localhost:9090
```

Do not pass `-ga`, and do not set `analytics account` in a lab, unless UEL has approved
analytics and a cookie-consent mechanism is in place.

## Author accessibility checklist
The tool handles the page itself; each lab's content is the author's responsibility.
- Every image has meaningful alt text: `![Wireframe of the home page](home.png)`.
  Use empty alt text only for purely decorative images.
- Use `###` for sub-headings inside a step, `####` below that; don't skip levels.
- Link text makes sense on its own ("Download the week 3 starter files", not "click here").
- Tables have a header row (Markdown requires one).
- Don't convey meaning by colour alone.
- Videos have captions; embedded content (CodePen, StackBlitz) has a text alternative or
  the same instructions in the lab.
- Code is real text in code blocks, never screenshots of code.

## If Google's CDN goes away
Exported pages load five small files from `https://storage.googleapis.com/claat-public/`.
A copy is kept in [`vendor/claat-public/`](vendor/claat-public/README.md) with
instructions for re-hosting it.

## Licence
Apache License 2.0, as upstream. Files changed in this fork carry a notice saying so.
