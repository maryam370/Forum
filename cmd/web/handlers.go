package main

import (
	"net/http"
)

func (app *app) storeLogin(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	id, err := app.users.Authenticate(r.PostForm.Get("email"), r.PostForm.Get("password"))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	session, _ := app.session.Get(r, "session-DB")
	// Set some session values.
	session.Values["userId"] = id
	session.Values[42] = 43
	// Save it before we write to the response/return from the handler.
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", 302)
}

func (app *app) getLogin(w http.ResponseWriter, r *http.Request) {
	// t, err := template.ParseFiles("./assets/html/login.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// t.Execute(w, nil)
	render(w, r, "login.page.html", nil)
}

func (app *app) storeRegister(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	err = app.users.Insert(r.PostForm.Get("name"), r.PostForm.Get("email"), r.PostForm.Get("password"))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/login", 302)
}

func (app *app) getRegister(w http.ResponseWriter, r *http.Request) {
	// t, err := template.ParseFiles("./assets/html/register.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// t.Execute(w, nil)
	render(w, r, "register.page.html", nil)
}
func (app *app) CreatePost(w http.ResponseWriter, r *http.Request) {
	// t, err := template.ParseFiles("./assets/html/create.posts.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// t.Execute(w, nil)
	render(w, r, "post.create.page.html", nil)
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
	// posts, err := app.posts.All()

	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }

	// t, err := template.ParseFiles("./assets/html/home.page.html")
	// if err != nil {
	// 	http.Error(w, err.Error(), 500)
	// 	return
	// }
	// //fmt.Println(posts)
	// t.Execute(w, map[string]any{"posts": posts})
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	posts, err := app.posts.All()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	render(w, r, "home.page.html", pageData{"Posts": posts})
}
