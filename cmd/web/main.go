package main

import (
	"database/sql"
	"log"
	"net/http"
	"session-db/internal/models/sqlite"

	"github.com/gorilla/sessions"
	_ "github.com/mattn/go-sqlite3"
)

type app struct {
	posts   *sqlite.PostModel
	users   *sqlite.UserModel
	session *sessions.CookieStore
}

func main() {

	db, err := sql.Open("sqlite3", "./internal/data/mydb.db")

	if err != nil {
		log.Fatal(err)
	}

	session := sessions.NewCookieStore([]byte("5suWidTUQkuossiimFX3XD4IV80zQTRo"))
	app := app{
		posts: &sqlite.PostModel{DB: db},
		users: &sqlite.UserModel{DB: db},
		session: session,
	}

	srv := http.Server{
		Addr:    ":8080",
		Handler: app.routes(),
	}

	log.Println("Listing on :8080")
	srv.ListenAndServe()
}
