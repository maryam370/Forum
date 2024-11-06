package main

import (
	"html/template"
	"net/http"
	"session-db/internal/models"
	"time"
)

type pageData map[string]any

var functions = template.FuncMap{
	"humanDate": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format("02 Jan 2006 at 15:04")
	},
}
func (app *app) render(w http.ResponseWriter, r *http.Request, page string, data pageData) {
    t, err := template.New(page).Funcs(functions).ParseFiles("./assets/html/"+page, "./assets/html/main.layout.html")
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }

    if data == nil {
        data = pageData{}
    }

    user, ok := r.Context().Value(contextKeyUser).(models.User)
    if ok {
        data["User"] = user
    }

    err = t.ExecuteTemplate(w, "main.layout.html", data)
    if err != nil {
        http.Error(w, err.Error(), 500)
    }
}
