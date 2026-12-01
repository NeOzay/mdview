package assets

import (
	"embed"
	"io/fs"
)

var (
	//go:embed github-markdown.css
	githubMarkdownCSS string

	//go:embed mermaid.min.js
	mermaidJS string

	//go:embed templates/page.html
	pageTemplate string

	//go:embed app.html
	appTemplate string

	//go:embed app.js app.css logic.mjs dom.js state.js theme.js layout.js tree.js
	//go:embed tabs.js tabdrag.js page.js palette.js chantiers.js workspaces.js
	shellFiles embed.FS
)

// AppTemplate est la page du shell, gabarit html/template.
func AppTemplate() string {
	return appTemplate
}

// ShellFiles sont les fichiers statiques du shell, servis sous /_mdview/.
func ShellFiles() fs.FS {
	return shellFiles
}

func GitHubMarkdownCSS() string {
	return githubMarkdownCSS
}

func MermaidJS() string {
	return mermaidJS
}

func PageTemplate() string {
	return pageTemplate
}
