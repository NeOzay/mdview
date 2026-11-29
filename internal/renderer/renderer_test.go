package renderer

import (
	"strings"
	"testing"
)

func TestRenderStandaloneHTML(t *testing.T) {
	renderer := New()

	output, err := renderer.Render([]byte("# Title\n\n```go\nfmt.Println(\"hi\")\n```"), Options{
		Title: "Example",
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	html := string(output)
	checks := []string{
		"<title>Example</title>",
		`class="markdown-body"`,
		"<h1 id=\"title\">Title</h1>",
		"Println",
		`data-theme-toggle`,
		`class="chroma"`,
	}

	for _, check := range checks {
		if !strings.Contains(html, check) {
			t.Fatalf("expected rendered HTML to contain %q", check)
		}
	}

	if strings.Contains(html, "ZgotmplZ") {
		t.Fatalf("expected embedded CSS to remain intact")
	}
}

func TestRenderIncludesLiveReloadWhenEnabled(t *testing.T) {
	renderer := New()

	output, err := renderer.Render([]byte("content"), Options{
		LiveReload:     true,
		ReloadEndpoint: "/ws",
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	html := string(output)
	if !strings.Contains(html, "new WebSocket") {
		t.Fatalf("expected live reload script to be present")
	}
	if !strings.Contains(html, `"/ws"`) {
		t.Fatalf("expected websocket endpoint to be embedded")
	}
}

func TestRenderIncludesMermaidAssetsWhenDiagramPresent(t *testing.T) {
	renderer := New()

	output, err := renderer.Render([]byte("```mermaid\ngraph TD\n  A --> B\n```"), Options{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	html := string(output)
	checks := []string{
		`<div class="mermaid-container">`,
		`class="mermaid-copy"`,
		`aria-label="Copy Mermaid code"`,
		`Copy code</button><pre class="mermaid">`,
		`<pre class="mermaid">`,
		`window.__mdviewRenderMermaid`,
		`Failed to render Mermaid diagram`,
		`navigator.clipboard.writeText`,
		`Failed to copy Mermaid code`,
	}

	for _, check := range checks {
		if !strings.Contains(html, check) {
			t.Fatalf("expected rendered HTML to contain %q", check)
		}
	}

	if strings.Contains(html, `class="chroma"`) {
		t.Fatalf("expected mermaid fences to bypass syntax highlighting")
	}
}

func TestRenderIncludesMermaidAssetsWhenDiagramPresentWithCRLF(t *testing.T) {
	renderer := New()

	output, err := renderer.Render([]byte("```mermaid\r\ngraph TD\r\n  A --> B\r\n```\r\n"), Options{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	html := string(output)
	checks := []string{
		`class="mermaid-copy"`,
		`<pre class="mermaid">`,
		`window.__mdviewRenderMermaid`,
		`Failed to render Mermaid diagram`,
	}

	for _, check := range checks {
		if !strings.Contains(html, check) {
			t.Fatalf("expected rendered HTML to contain %q", check)
		}
	}
}

func TestRenderFenceWithoutLanguageIsNotHighlighted(t *testing.T) {
	renderer := New()

	output, err := renderer.Render([]byte("```\n│  ① ingest — détection, à l'étape\n└─ a < b & c\n```"), Options{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	html := string(output)
	checks := []string{
		"<pre><code>",
		"│  ① ingest — détection, à l'étape",
		"└─ a &lt; b &amp; c",
	}

	for _, check := range checks {
		if !strings.Contains(html, check) {
			t.Fatalf("expected rendered HTML to contain %q", check)
		}
	}

	if strings.Contains(html, `class="chroma"`) {
		t.Fatalf("expected fences without a language to bypass syntax highlighting")
	}
}

func TestRenderFenceWithUnknownLanguageIsNotHighlighted(t *testing.T) {
	renderer := New()

	output, err := renderer.Render([]byte("```foo\nbar baz\n```"), Options{})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	html := string(output)
	if !strings.Contains(html, "bar baz") {
		t.Fatalf("expected rendered HTML to contain %q", "bar baz")
	}

	if strings.Contains(html, `class="chroma"`) {
		t.Fatalf("expected fences with an unknown language to bypass syntax highlighting")
	}
}

func TestLiveReloadScriptFiltersOnPagePath(t *testing.T) {
	output, err := New().Render([]byte("x"), Options{LiveReload: true, ReloadPath: "/docs/a.md"})
	if err != nil {
		t.Fatal(err)
	}
	html := string(output)
	for _, c := range []string{`var pagePath = "/docs/a.md";`, `msg.type !== "change" || msg.path !== pagePath`, `JSON.parse(event.data)`} {
		if !strings.Contains(html, c) {
			t.Errorf("expected reload script to contain %q", c)
		}
	}
	if strings.Contains(html, `"reload"`) {
		t.Errorf("expected the old reload message to be gone")
	}
}

func TestLiveReloadScriptEscapesPath(t *testing.T) {
	output, err := New().Render([]byte("x"), Options{LiveReload: true, ReloadPath: "/</script><script>alert(1)//x.md"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(output), "</script><script>alert(1)") {
		t.Fatalf("expected the page path to be escaped in the script")
	}
}

func TestPageHidesToolbarWhenEmbedded(t *testing.T) {
	output, err := New().Render([]byte("x"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	html := string(output)
	for _, c := range []string{`window.self !== window.top`, `classList.add("embedded")`, `.embedded .page-toolbar`} {
		if !strings.Contains(html, c) {
			t.Errorf("expected page to contain %q", c)
		}
	}
}
