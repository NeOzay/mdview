package renderer

import (
	"bytes"
	"fmt"
	"html"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// Formats de front matter reconnus.
const (
	FormatTOML = "toml"
	FormatYAML = "yaml"
)

// FrontMatter est le bloc détaché en tête d'un fichier Markdown.
type FrontMatter struct {
	Format string // FormatTOML ou FormatYAML
	Raw    string // le bloc, sans ses délimiteurs
	// Fields et Data ne sont remplis que pour un TOML lisible : Fields dans
	// l'ordre du fichier, Data tel que le décodeur le rend.
	Fields []Field
	Data   map[string]any
	Err    error // erreur de décodage TOML ; nil pour un YAML, jamais décodé
}

// Field est une clé du front matter, chemin pointé compris pour une table.
type Field struct {
	Key   string
	Value any
}

// SplitFrontMatter détache un bloc `+++ … +++` (TOML) ou `--- … ---` (YAML)
// placé en toute première ligne. Sans délimiteur fermant, il n'y a pas de
// front matter et le contenu revient tel quel.
func SplitFrontMatter(content []byte) (FrontMatter, []byte, bool) {
	text := bytes.TrimPrefix(content, []byte("\ufeff"))

	firstLine, rest, ok := cutLine(text)
	if !ok {
		return FrontMatter{}, content, false
	}
	var format string
	switch string(bytes.TrimRight(firstLine, " \t")) {
	case "+++":
		format = FormatTOML
	case "---":
		format = FormatYAML
	default:
		return FrontMatter{}, content, false
	}
	delim := string(bytes.TrimRight(firstLine, " \t"))

	offset := 0
	for offset <= len(rest) {
		line, next, hasNext := cutLine(rest[offset:])
		trimmed := string(bytes.TrimRight(line, " \t"))
		if trimmed == delim || (format == FormatYAML && trimmed == "...") {
			fm := FrontMatter{Format: format, Raw: string(rest[:offset])}
			if format == FormatTOML {
				fm.Fields, fm.Data, fm.Err = DecodeTOML(fm.Raw)
			}
			return fm, next, true
		}
		if !hasNext {
			break
		}
		offset = len(rest) - len(next)
	}
	return FrontMatter{}, content, false
}

// cutLine coupe la première ligne, fin de ligne (\n ou \r\n) retirée. ok est
// faux quand il n'y a pas de fin de ligne.
func cutLine(b []byte) (line []byte, rest []byte, ok bool) {
	i := bytes.IndexByte(b, '\n')
	if i < 0 {
		return b, nil, false
	}
	return bytes.TrimSuffix(b[:i], []byte("\r")), b[i+1:], true
}

// DecodeTOML décode un front matter TOML et rend ses clés feuilles dans
// l'ordre du fichier. Un tableau de tables reste une seule valeur.
func DecodeTOML(raw string) ([]Field, map[string]any, error) {
	data := map[string]any{}
	meta, err := toml.Decode(raw, &data)
	if err != nil {
		return nil, nil, err
	}

	var fields []Field
	var arrayTables []string
	for _, key := range meta.Keys() {
		dotted := strings.Join(key, ".")
		if hasPrefixKey(dotted, arrayTables) {
			continue
		}
		switch meta.Type(key...) {
		case "Hash":
			continue // en-tête de table : ses clés suivent
		case "ArrayHash":
			arrayTables = append(arrayTables, dotted)
		}
		fields = append(fields, Field{Key: dotted, Value: lookup(data, key)})
	}
	return fields, data, nil
}

func hasPrefixKey(key string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(key, p+".") {
			return true
		}
	}
	return false
}

func lookup(data map[string]any, key toml.Key) any {
	var current any = data
	for _, part := range key {
		m, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = m[part]
	}
	return current
}

// IsMarker dit si une valeur est un Marqueur de gabarit : `<À REMPLIR…>` ou
// `<OPTIONNEL…>`.
func IsMarker(value string) bool {
	return strings.HasSuffix(value, ">") &&
		(strings.HasPrefix(value, "<À REMPLIR") || strings.HasPrefix(value, "<OPTIONNEL"))
}

// renderFrontMatter rend le bloc détaché : un tableau `clé | valeur` pour un
// TOML lisible, un bloc de code coloré sinon.
func renderFrontMatter(fm FrontMatter) string {
	var b strings.Builder
	label := strings.ToUpper(fm.Format)
	b.WriteString(`<details class="frontmatter" open>` + "\n")
	b.WriteString(`<summary>Front matter <span class="frontmatter-format">` + label + `</span>`)
	if fm.Err != nil {
		b.WriteString(` <span class="frontmatter-error" title="` + html.EscapeString(fm.Err.Error()) + `">illisible</span>`)
	}
	b.WriteString("</summary>\n")

	if fm.Format == FormatTOML && fm.Err == nil {
		b.WriteString("<table>\n<tbody>\n")
		for _, f := range fm.Fields {
			b.WriteString("<tr><th>")
			b.WriteString(html.EscapeString(f.Key))
			b.WriteString("</th><td>")
			b.WriteString(renderValue(f.Value))
			b.WriteString("</td></tr>\n")
		}
		b.WriteString("</tbody>\n</table>\n")
	} else {
		b.WriteString(highlightCode(fm.Raw, fm.Format))
	}

	b.WriteString("</details>\n")
	return b.String()
}

func renderValue(value any) string {
	switch v := value.(type) {
	case string:
		if IsMarker(v) {
			return `<span class="frontmatter-marker">` + html.EscapeString(v) + `</span>`
		}
		return html.EscapeString(v)
	case []any:
		if len(v) == 0 {
			return `<span class="frontmatter-empty">[]</span>`
		}
		if isTableArray(v) {
			return `<code>` + html.EscapeString(formatScalar(v)) + `</code>`
		}
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = `<code>` + html.EscapeString(formatScalar(item)) + `</code>`
		}
		return strings.Join(parts, " ")
	case []map[string]any:
		return `<code>` + html.EscapeString(formatScalar(v)) + `</code>`
	case map[string]any:
		if len(v) == 0 {
			return `<span class="frontmatter-empty">{}</span>`
		}
		return `<code>` + html.EscapeString(formatScalar(v)) + `</code>`
	case nil:
		return ""
	default:
		return html.EscapeString(formatScalar(v))
	}
}

func isTableArray(items []any) bool {
	for _, item := range items {
		if _, ok := item.(map[string]any); ok {
			return true
		}
	}
	return false
}

// formatScalar écrit une valeur décodée sous une forme proche du TOML.
func formatScalar(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case time.Time:
		return formatTime(v)
	case fmt.Stringer:
		return v.String()
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = formatScalar(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case []map[string]any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = formatScalar(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = k + " = " + formatScalar(v[k])
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	default:
		return fmt.Sprint(v)
	}
}

// highlightCode colore un bloc par chroma, classes CSS comme les blocs de code
// du Markdown ; un langage inconnu retombe en texte brut.
func highlightCode(code string, language string) string {
	return highlightWith(lexers.Get(language), code)
}

// highlightWith colore par le lexer donné ; nil retombe en texte brut. Les
// options de format s'ajoutent aux classes CSS.
func highlightWith(lexer chroma.Lexer, code string, options ...chromahtml.Option) string {
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	iterator, err := lexer.Tokenise(nil, code)
	if err == nil {
		var out bytes.Buffer
		formatter := chromahtml.New(append([]chromahtml.Option{chromahtml.WithClasses(true)}, options...)...)
		if err = formatter.Format(&out, styles.Get("github"), iterator); err == nil {
			return out.String()
		}
	}
	return "<pre><code>" + html.EscapeString(code) + "</code></pre>"
}

// formatTime rend une date TOML comme le fichier l'écrit : le décodeur marque
// les dates, heures et date-heures locales par le nom de leur fuseau.
func formatTime(t time.Time) string {
	switch t.Location().String() {
	case "date-local":
		return t.Format("2006-01-02")
	case "time-local":
		return t.Format("15:04:05")
	case "datetime-local":
		return t.Format("2006-01-02T15:04:05")
	default:
		return t.Format(time.RFC3339)
	}
}
