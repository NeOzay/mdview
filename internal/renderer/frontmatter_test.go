package renderer

import (
	"strings"
	"testing"
)

const tomlDoc = `+++
gabarit = "suivi"
titre = "Un <titre> & co"
session = 2
"créé" = 2026-11-29
skills = []
plan = "<À REMPLIR chemin>"
audit = "<OPTIONNEL>"
tags = ["a", "b"]

[meta]
auteur = "moi"
+++

# Corps

Texte.
`

func render(t *testing.T, content string) string {
	t.Helper()
	out, err := New().Render([]byte(content), Options{Title: "t"})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	return string(out)
}

func TestSplitFrontMatterTOMLKeepsFileOrder(t *testing.T) {
	fm, body, ok := SplitFrontMatter([]byte(tomlDoc))
	if !ok || fm.Format != FormatTOML || fm.Err != nil {
		t.Fatalf("SplitFrontMatter() = %+v, ok=%v", fm, ok)
	}
	var keys []string
	for _, f := range fm.Fields {
		keys = append(keys, f.Key)
	}
	want := "gabarit titre session créé skills plan audit tags meta.auteur"
	if got := strings.Join(keys, " "); got != want {
		t.Fatalf("keys = %q, want %q", got, want)
	}
	if !strings.HasPrefix(string(body), "\n# Corps") {
		t.Fatalf("body = %q", body)
	}
	if fm.Data["gabarit"] != "suivi" {
		t.Fatalf("Data[gabarit] = %v", fm.Data["gabarit"])
	}
}

func TestRenderTOMLFrontMatterAsTable(t *testing.T) {
	html := render(t, tomlDoc)

	checks := []string{
		`<details class="frontmatter" open>`,
		`<span class="frontmatter-format">TOML</span>`,
		`<tr><th>gabarit</th><td>suivi</td></tr>`,
		`<tr><th>titre</th><td>Un &lt;titre&gt; &amp; co</td></tr>`,
		`<tr><th>session</th><td>2</td></tr>`,
		`<tr><th>créé</th><td>2026-11-29</td></tr>`,
		`<tr><th>skills</th><td><span class="frontmatter-empty">[]</span></td></tr>`,
		`<tr><th>plan</th><td><span class="frontmatter-marker">&lt;À REMPLIR chemin&gt;</span></td></tr>`,
		`<tr><th>audit</th><td><span class="frontmatter-marker">&lt;OPTIONNEL&gt;</span></td></tr>`,
		`<tr><th>tags</th><td><code>a</code> <code>b</code></td></tr>`,
		`<tr><th>meta.auteur</th><td>moi</td></tr>`,
		`<h1 id="corps">Corps</h1>`,
	}
	for _, c := range checks {
		if !strings.Contains(html, c) {
			t.Errorf("expected HTML to contain %q", c)
		}
	}
	if strings.Index(html, "gabarit") > strings.Index(html, "<th>meta.auteur") {
		t.Errorf("expected file order in table")
	}
	if strings.Contains(html, "+++") {
		t.Errorf("expected no +++ in rendered HTML")
	}
}

func TestRenderInvalidTOMLAsCode(t *testing.T) {
	html := render(t, "+++\nclé = = 1\n+++\n\n# Corps\n")

	for _, c := range []string{`class="frontmatter"`, `frontmatter-error`, `class="chroma"`, `<h1 id="corps">Corps</h1>`} {
		if !strings.Contains(html, c) {
			t.Errorf("expected HTML to contain %q", c)
		}
	}
	if strings.Contains(html, "<table>") {
		t.Errorf("expected invalid TOML not to be rendered as a table")
	}
	if strings.Contains(html, "+++") {
		t.Errorf("expected no +++ in rendered HTML")
	}
}

func TestRenderYAMLFrontMatterAsCode(t *testing.T) {
	html := render(t, "---\ntitle: Vieux\ntags: [a]\n---\n\nCorps.\n")

	for _, c := range []string{`class="frontmatter"`, `<span class="frontmatter-format">YAML</span>`, `class="chroma"`, "<p>Corps.</p>"} {
		if !strings.Contains(html, c) {
			t.Errorf("expected HTML to contain %q", c)
		}
	}
	if strings.Contains(html, "<hr>") || strings.Contains(html, "<h2") {
		t.Errorf("expected YAML delimiters not to render as Markdown")
	}
}

func TestRenderWithoutFrontMatterUnchanged(t *testing.T) {
	cases := []string{
		"# Titre\n\nTexte.\n",
		"Texte\n\n---\n\nSuite.\n",        // règle horizontale hors tête
		"+++\nnon fermé = 1\n\n# Titre\n", // sans délimiteur fermant
	}
	for _, content := range cases {
		html := render(t, content)
		if strings.Contains(html, `class="frontmatter"`) {
			t.Errorf("%q: unexpected front matter block", content)
		}
	}
}

func TestSplitFrontMatterCRLFAndBOM(t *testing.T) {
	fm, body, ok := SplitFrontMatter([]byte("\ufeff+++\r\na = 1\r\n+++\r\nCorps\r\n"))
	if !ok || fm.Err != nil || len(fm.Fields) != 1 || fm.Fields[0].Key != "a" {
		t.Fatalf("SplitFrontMatter() = %+v, ok=%v", fm, ok)
	}
	if string(body) != "Corps\r\n" {
		t.Fatalf("body = %q", body)
	}
}
