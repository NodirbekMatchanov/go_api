package repository

import (
	"database/sql"
	"errors"
	"go_order_service/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) (*ProductRepository, error) {
	if db == nil {
		return nil, errors.New("подключение к БД не может быть nil")
	}

	return &ProductRepository{db: db}, nil
}

func (repo *ProductRepository) GetProducts() ([]models.Product, error) {
	query := "Select id, title, price from products where true"

	rows, errors := repo.db.Query(query)

	if errors != nil {
		return nil, errors
	}

	defer rows.Close()

	product := models.Product{}
	productList := []models.Product{}

	for rows.Next() {
		err := rows.Scan(&product.ID, &product.Price, &product.Title)

		if err != nil {
			return nil, err
		}

		productList = append(productList, product)

	}

	return productList, nil
}
