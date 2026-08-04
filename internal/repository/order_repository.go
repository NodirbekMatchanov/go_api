package repository

import (
	"database/sql"
	"errors"
)

type OrderRepository struct {
	db *sql.DB
}

/*это код повторяется почти логика одинакого для всех репо нужно сделать универсал*/
func NewOrderRepository(db *sql.DB) (*OrderRepository, error) {
	if db == nil {
		return nil, errors.New("подключение к БД не может быть nil")
	}

	return &OrderRepository{db: db}, nil
}
