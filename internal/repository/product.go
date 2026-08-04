package repository

import (
	"go_order_service/internal/models"
)

func (repo *Repository) GetProducts() ([]models.Product, error) {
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

func (repo *Repository) GetProductByID(productID int) (*models.Product, error) {
	query := "Select id, title, price from products where id = $1"
	row := repo.db.QueryRow(query, productID)
	product := models.Product{}
	err := row.Scan(&product.ID, &product.Price, &product.Title)
	if err != nil {
		return nil, err
	}
	return &product, nil
}
