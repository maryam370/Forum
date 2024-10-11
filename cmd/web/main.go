package main

import (
	"database/sql"
	"log"
	"net/http"
	"session-db/internal/models/sqlite"

	_ "github.com/mattn/go-sqlite3"
)

type app struct {
	posts *sqlite.PostModel
	users *sqlite.UserModel
}

func main() {

	db, err := sql.Open("sqlite3", "./internal/data/mydb.db")

	if err != nil {
		log.Fatal(err)
	}

	app := app{
		posts: &sqlite.PostModel{DB: db},
		users: &sqlite.UserModel{DB: db},
	}

	srv := http.Server{
		Addr:    ":8080",
		Handler: app.routes(),
	}

	log.Println("Listing on :8080")
	srv.ListenAndServe()
}
