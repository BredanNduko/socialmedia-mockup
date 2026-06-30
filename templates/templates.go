package templates

import (
	"html/template"
	"net/http"
	"sync"

	"forum/middleware"
)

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
	}).ParseFiles("templates/base.html", "templates/"+name)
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
