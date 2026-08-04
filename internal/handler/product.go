package handler

import (
	"fmt"
	"net/http"
)

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	// Реализация создания продукта
	fmt.Println("CreateProduct called")
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	// Реализация получения продукта
	productID := r.URL.Query().Get("id")
	if productID == "" {
		http.Error(w, "Product ID is required", http.StatusBadRequest)
		return
	}
	fmt.Println("GetProduct called")
}
