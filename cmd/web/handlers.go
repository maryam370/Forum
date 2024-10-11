package main

import (
	"html/template"
	"net/http"
)

func (app *app) CreatePost(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./assets/html/create.posts.page.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	t.Execute(w, nil)
}

func (app *app) StorePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	err = app.posts.Insert(r.PostForm.Get("title"), r.PostForm.Get("content"))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (app *app) getHome(w http.ResponseWriter, r *http.Request) {
	posts, err := app.posts.All()

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	t, err := template.ParseFiles("./assets/html/home.page.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	//fmt.Println(posts)
	t.Execute(w, map[string]any{"posts": posts})
}
