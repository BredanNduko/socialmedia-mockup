package templates

import (
	"embed"
	"html/template"
	"net/http"
	"sync"

	"forum/middleware"
)

// The pages are built into the program, so it can be started from any folder.
//
//go:embed *.html
var files embed.FS

var (
	templates = map[string]*template.Template{}
	mu        sync.RWMutex
)

func getTemplate(name string) *template.Template {
	mu.RLock()
	tmpl, ok := templates[name]
	mu.RUnlock()
	if ok {
		return tmpl
	}

	mu.Lock()
	defer mu.Unlock()

	// Parse base.html + the specific page template together
	tmpl, err := template.New("base.html").Funcs(template.FuncMap{
		"formatLastSeen": middleware.FormatLastSeen,
	}).ParseFS(files, "base.html", name)
	if err != nil {
		panic(err)
	}
	templates[name] = tmpl
	return tmpl
}

func Render(w http.ResponseWriter, name string, data interface{}) {
	tmpl := getTemplate(name)
	err := tmpl.ExecuteTemplate(w, name, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
