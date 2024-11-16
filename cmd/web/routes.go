package main

import "net/http"

func (app *app) routes() http.Handler {
	mux := http.NewServeMux()
	
	// Serve static files first to avoid conflicts
	mux.Handle("/stylesheets/", http.StripPrefix("/stylesheets/", http.FileServer(http.Dir("assets/stylesheets"))))

	mux.HandleFunc("/", app.getHome)
	mux.HandleFunc("GET /posts/create", app.CreatePost)
	mux.HandleFunc("POST /posts/create", app.StorePost)
	mux.HandleFunc("GET /register", app.getRegister)
	mux.HandleFunc("POST /register", app.storeRegister)
	mux.HandleFunc("GET /login", app.getLogin)
	mux.HandleFunc("POST /login", app.storeLogin)
	mux.HandleFunc("GET /logout", app.Logout)
	mux.HandleFunc("POST /logout", app.Logout)
	mux.HandleFunc("/post/view", app.ViewPostHandler)
	mux.HandleFunc("/like", app.LikeHandler)
	mux.HandleFunc("/comment", app.CommentHandler)
	mux.HandleFunc("/commentlike",app.LikeCommentHandler)
	return app.authenticate(mux)
}
