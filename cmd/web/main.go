//go:build js && wasm

// The browser demo. It runs the same pages as the server, inside the visitor's own browser.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall/js"

	"forum/app"
	"forum/middleware"
)

func main() {
	db, err := sql.Open("sqljs", "")
	if err != nil {
		log.Fatal(err)
	}
	site, err := app.New(db)
	if err != nil {
		log.Fatal(err)
	}
	if err := addSamples(db); err != nil {
		log.Fatal(err)
	}

	js.Global().Set("forumApp", map[string]any{
		"request": js.FuncOf(func(_ js.Value, args []js.Value) any {
			method, address, accept, form, cookie := args[0].String(), args[1].String(), args[2].String(), args[3].String(), args[4].String()
			return promise(func() any { return answer(site, method, address, accept, form, cookie) })
		}),
		"signIn": js.FuncOf(func(_ js.Value, args []js.Value) any {
			w := httptest.NewRecorder()
			middleware.StartSession(w, httptest.NewRequest(http.MethodPost, "/login", nil), args[0].Int())
			return cookieFrom(w, "")
		}),
	})
	js.Global().Call("forumReady")
	select {}
}

func promise(work func() any) js.Value {
	return js.Global().Get("Promise").New(js.FuncOf(func(_ js.Value, resolve []js.Value) any {
		go func() { resolve[0].Invoke(work()) }()
		return nil
	}))
}

func answer(site http.Handler, method, address, accept, form, cookie string) any {
	r := httptest.NewRequest(method, address, strings.NewReader(form))
	r.Header.Set("Accept", accept)
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	w := httptest.NewRecorder()
	site.ServeHTTP(w, r)
	return map[string]any{
		"status":   w.Code,
		"location": w.Header().Get("Location"),
		"body":     w.Body.String(),
		"cookie":   cookieFrom(w, cookie),
	}
}

// cookieFrom keeps the visitor's cookie up to date, the way a browser does.
func cookieFrom(w *httptest.ResponseRecorder, old string) string {
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			return ""
		}
		return c.Name + "=" + c.Value
	}
	return old
}
