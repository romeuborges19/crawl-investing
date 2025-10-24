package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func SaveArticle(a *Article, db *sql.DB) bool {
	stmt := `INSERT INTO noticias(title, content, date, url) VALUES ($1, $2, $3, $4)`
	_, err := db.Exec(stmt, a.title, a.content, a.date, a.url)
	if err != nil {
		log.Fatal(err)
	}
	return true
}

func OpenConn() (*sql.DB, error) {
	connStr := "host=localhost port=5436 user=postgres password=changeme dbname=romeu sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	return db, err
}
