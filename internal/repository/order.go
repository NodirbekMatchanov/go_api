package repository

import "go_order_service/internal/models"

func (repo *Repository) GetOrders() ([]models.Order, error) {
	query := "Select order_id, client_phone, total_price from orders where true"
	rows, errors := repo.db.Query(query)

	if errors != nil {
		return nil, errors
	}
	defer rows.Close()
	order := models.Order{}
	orderList := []models.Order{}

	for rows.Next() {
		err := rows.Scan(&order.OrderID, &order.ClientPhone, &order.TotalPrice)
		if err != nil {
			return nil, err
		}
		orderList = append(orderList, order)
	}
	return orderList, nil
}

func (repo *Repository) GetOrderByID(orderID int) (*models.Order, error) {
	query := "Select order_id, client_phone, total_price from orders where order_id = $1"
	row := repo.db.QueryRow(query, orderID)
	order := models.Order{}
	err := row.Scan(&order.OrderID, &order.ClientPhone, &order.TotalPrice)
	if err != nil {
		return nil, err
	}
	return &order, nil
}
