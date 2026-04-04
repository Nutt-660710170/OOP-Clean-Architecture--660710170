package http

import (
	"net/http"

	"backend/usecase"
)

// Router สร้าง routes สำหรับ HTTP server
func Router(orderUC *usecase.OrderUseCase) *http.ServeMux {
	mux := http.NewServeMux()

	// Handlers
	coffeeHandler := NewCoffeeHandler(orderUC)
	orderHandler := NewOrderHandler(orderUC)

	// Coffee routes
	mux.HandleFunc("/api/coffees", coffeeHandler.GetCoffees)

	// Order routes
	mux.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			orderHandler.CreateOrder(w, r)
		} else if r.Method == http.MethodGet {
			orderHandler.GetOrders(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/orders/summary", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			orderHandler.GetSummary(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	return mux
}
