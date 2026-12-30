package templates

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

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
		"ago":            ago,
		"count":          count,
		"likeButton": func(kind string, id, n int, liked bool) map[string]any {
			return map[string]any{"Action": "/" + kind + "/" + strconv.Itoa(id) + "/like", "Count": n, "Liked": liked}
		},
	}).ParseFS(files, "base.html", name)
	if err != nil {
		panic(err)
	}
	templates[name] = tmpl
	return tmpl
}

func Render(w http.ResponseWriter, name string, data any) {
	RenderStatus(w, http.StatusOK, name, data)
}

// RenderStatus builds the whole page before sending any of it, so a mistake in a template
// gives an error and not half a page.
func RenderStatus(w http.ResponseWriter, status int, name string, data any) {
	var out bytes.Buffer
	if err := getTemplate(name).ExecuteTemplate(&out, name, data); err != nil {
		log.Println("template:", err)
		http.Error(w, "Something went wrong here. Please try again.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = out.WriteTo(w)
}

// ago says how long ago something was written.
func ago(t time.Time) string {
	since := time.Since(t)
	switch {
	case since < time.Minute:
		return "just now"
	case since < time.Hour:
		return count(int(since.Minutes()), "minute", "minutes") + " ago"
	case since < 24*time.Hour:
		return count(int(since.Hours()), "hour", "hours") + " ago"
	case since < 7*24*time.Hour:
		return count(int(since.Hours()/24), "day", "days") + " ago"
	case t.Year() == time.Now().Year():
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
