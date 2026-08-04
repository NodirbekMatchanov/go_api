package models

type Order struct {
	OrderID int `int:order_id`
	ClientPhone string `string:client_phone`
	TotalPrice float64 `float64:total_price`
	CreatedAt int
}