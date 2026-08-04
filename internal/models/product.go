package models

type Product struct {
	ID    int     `int:id`
	Title string  `string:title`
	Price float64 `float64:price`
}
