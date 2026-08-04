package main

import (
	"database/sql"
	"fmt"
	"net/http"
)

func main() {

	fmt.Println("Start")
	db, err := sql.Open("pgx", "postgres://postgres:rare123@localhost:5432/shop?sslmode=disable")

	if err != nil {
		panic(err)
	}

	defer db.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Println("home") })

	http.ListenAndServe(":8080", nil)
}
