package handler

import (
	"fmt"
	"net/http"
)

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// Реализация создания заказа
	fmt.Println("CreateOrder called")
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	// Реализация получения заказа
	orderID := r.URL.Query().Get("id")
	if orderID == "" {
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}
	fmt.Println("GetOrder called")
}
