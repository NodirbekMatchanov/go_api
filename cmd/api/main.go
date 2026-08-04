package main

import (
	"database/sql"
	"fmt"
	"go_order_service/internal/handler"
	"go_order_service/internal/repository"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {

	fmt.Println("Start")
	db, err := sql.Open("pgx", "postgres://postgres:postgres@localhost:5433/shop?sslmode=disable")

	if err != nil {
		panic(err)
	}

	if err := db.Ping(); err != nil {
		panic(err)
	}

	defer db.Close()

	repo, err := repository.NewRepository(db)
	if err != nil {
		panic(err)
	}

	handler := handler.NewHandler(repo)

	http.HandleFunc("/products", handler.GetProduct)
	http.HandleFunc("/orders", handler.GetOrder)

	http.ListenAndServe(":8080", nil)
}
