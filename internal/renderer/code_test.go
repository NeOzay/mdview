package renderer

import (
	"strings"
	"testing"
)

func TestIsText(t *testing.T) {
	cases := []struct {
		name string
		head string
		want bool
	}{
		{"contract.toml", "a = 1\n", true},
		{"outil.py", "print('é')\n", true},
		{"data.json", "{}", true},
		{"page.html", "<script>alert(1)</script>", true},
		{"NOTES", "texte sans extension, é à ç\n", true},
		{"journal.log", "", true},
		{"photo.png", "\x89PNG\r\n", false},
		{"logo.svg", "<svg></svg>", false},
		{"doc.pdf", "%PDF-1.7", false},
		{"go.mod", "module x\n", true}, // .mod est de l'audio pour la base MIME
		{"blob.bin", "abc\x00def", false},
		{"latin1.txt2", "caf\xe9 cr\xe8me", false},
		{"coupe.txt2", "abc\xc3", true}, // caractère coupé en fin de tête
	}
	for _, c := range cases {
		if got := IsText(c.name, []byte(c.head)); got != c.want {
			t.Errorf("IsText(%q) = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRenderCodeHighlightsByFileName(t *testing.T) {
	for name, src := range map[string]string{
		"contract.toml": "[table]\ncle = \"valeur\"\n",
		"outil.py":      "def f():\n    return 1\n",
		"data.json":     "{\"a\": [1, 2]}\n",
	} {
		out, err := New().RenderCode([]byte(src), name, Options{Title: name, RawURL: "/x?raw"})
		if err != nil {
			t.Fatalf("RenderCode(%s) error = %v", name, err)
		}
		html := string(out)
		for _, c := range []string{`class="markdown-body"`, `class="chroma"`, `class="ln"`, `<span class="code-name">` + name, `href="/x?raw"`} {
			if !strings.Contains(html, c) {
				t.Errorf("%s: expected HTML to contain %q", name, c)
			}
		}
		if !strings.Contains(html, `<span class="k`) && !strings.Contains(html, `<span class="n`) && !strings.Contains(html, `<span class="s`) {
			t.Errorf("%s: expected chroma token classes", name)
		}
	}
}

func TestRenderCodeEscapesHTML(t *testing.T) {
	out, err := New().RenderCode([]byte("<script>alert(1)</script>"), "page.html", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "<script>alert(1)") {
		t.Fatalf("expected HTML source to be escaped")
	}
}

func TestRenderCodeUnknownExtensionIsPlainText(t *testing.T) {
	out, err := New().RenderCode([]byte("a < b\n"), "NOTES", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "a &lt; b") {
		t.Fatalf("expected escaped plain text")
	}
}

func TestRenderTooLargeLinksToRaw(t *testing.T) {
	out, err := New().RenderTooLarge("gros.log", 3<<20, Options{RawURL: "/gros.log?raw"})
	if err != nil {
		t.Fatal(err)
	}
	html := string(out)
	if !strings.Contains(html, `class="code-too-large"`) || !strings.Contains(html, `href="/gros.log?raw"`) {
		t.Fatalf("expected a link to the raw file")
	}
}

func TestRenderCodeGoModIsPlainText(t *testing.T) {
	out, err := New().RenderCode([]byte("module x\n"), "go.mod", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "Modula") {
		t.Fatalf("expected go.mod not to be highlighted as Modula-2")
	}
}
