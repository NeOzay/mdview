package renderer

import (
	"bytes"
	"fmt"
	"html"
	"mime"
	"path/filepath"
	"strings"
	"unicode/utf8"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
)

// MaxCodeSize est la taille au-delà de laquelle un fichier texte ne se rend
// plus en page, mais par un lien vers son brut.
const MaxCodeSize = 2 << 20

// SniffSize est la longueur de tête lue pour juger qu'un fichier est du texte.
const SniffSize = 8 << 10

// IsText dit si un fichier non Markdown se rend en page de code : son
// extension est connue de chroma, ou sa tête est de l'UTF-8 sans octet nul.
// Images et PDF n'en sont jamais : le navigateur les affiche lui-même.
func IsText(name string, head []byte) bool {
	if isBrowserMedia(name) {
		return false
	}
	if lexers.Match(filepath.Base(name)) != nil {
		return true
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return false
	}
	return validUTF8Prefix(head)
}

func isBrowserMedia(name string) bool {
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	return strings.HasPrefix(contentType, "image/") ||
		strings.HasPrefix(contentType, "application/pdf")
}

// validUTF8Prefix tolère un caractère coupé en fin de tête : la tête est une
// tranche arbitraire du fichier.
func validUTF8Prefix(head []byte) bool {
	for cut := 0; cut < utf8.UTFMax && cut <= len(head); cut++ {
		if utf8.Valid(head[:len(head)-cut]) {
			return true
		}
	}
	return false
}

// plainTextNames sont des noms que chroma rattache à tort à un langage :
// `*.mod` y est du Modula-2.
var plainTextNames = map[string]bool{"go.mod": true, "go.sum": true, "go.work": true}

// RenderCode rend un fichier texte dans la page de mdview, coloré par le
// lexer que chroma associe à son nom, en texte brut à défaut.
func (r *Renderer) RenderCode(content []byte, name string, opts Options) ([]byte, error) {
	lexer := lexers.Match(filepath.Base(name))
	if plainTextNames[filepath.Base(name)] || lexer == nil {
		lexer = lexers.Get("plaintext")
	}
	label := "texte"
	if lexer != nil {
		label = lexer.Config().Name
	}

	var b strings.Builder
	b.WriteString(codeHeader(name, label, int64(len(content)), opts.RawURL))
	b.WriteString(highlightWith(lexer, string(content), chromahtml.WithLineNumbers(true)))
	return r.executePage(r.newPageData(b.String(), opts))
}

// RenderTooLarge rend la page d'un fichier texte trop gros pour être coloré :
// un lien vers son brut.
func (r *Renderer) RenderTooLarge(name string, size int64, opts Options) ([]byte, error) {
	var b strings.Builder
	b.WriteString(codeHeader(name, "texte", size, opts.RawURL))
	fmt.Fprintf(&b, `<p class="code-too-large">Fichier de %s, au-delà de %s : il ne se colore pas. <a href="%s">Ouvrir le brut</a>.</p>`,
		formatSize(size), formatSize(MaxCodeSize), html.EscapeString(opts.RawURL))
	return r.executePage(r.newPageData(b.String(), opts))
}

func codeHeader(name string, language string, size int64, rawURL string) string {
	var b strings.Builder
	b.WriteString(`<div class="code-header"><span class="code-name">`)
	b.WriteString(html.EscapeString(filepath.Base(name)))
	b.WriteString(`</span> <span class="code-meta">`)
	b.WriteString(html.EscapeString(language) + " · " + formatSize(size))
	b.WriteString(`</span>`)
	if rawURL != "" {
		b.WriteString(` <a class="code-raw" href="` + html.EscapeString(rawURL) + `">brut</a>`)
	}
	b.WriteString("</div>\n")
	return b.String()
}

func formatSize(size int64) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%.1f Mo", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.1f Ko", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%d o", size)
	}
}
