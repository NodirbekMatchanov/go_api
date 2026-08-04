package repository

import (
	"database/sql"
	"errors"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) (*Repository, error) {

	if db == nil {
		return nil, errors.New("подключение к БД не может быть nil")
	}

	return &Repository{db: db}, nil
}
