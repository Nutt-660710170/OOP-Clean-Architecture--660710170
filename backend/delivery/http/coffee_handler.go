package http

import (
	"encoding/json"
	"net/http"

	"backend/usecase"
)

// CoffeeHandler = อันตัวรับส่งข้อมูล HTTP สำหรับกาแฟ
type CoffeeHandler struct {
	orderUseCase *usecase.OrderUseCase
}

// NewCoffeeHandler สร้าง handler ใหม่
func NewCoffeeHandler(uc *usecase.OrderUseCase) *CoffeeHandler {
	return &CoffeeHandler{
		orderUseCase: uc,
	}
}

// GetCoffees = Handler สำหรับ GET /coffees
// ✅ เรียก usecase เท่านั้น
// ✅ ไม่ query database โดยตรง
// ✅ Response เป็น JSON
func (h *CoffeeHandler) GetCoffees(w http.ResponseWriter, r *http.Request) {
	// เรียก usecase ดึงเมนูกาแฟ
	coffees, err := h.orderUseCase.GetMenu()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Response สำเร็จ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"coffees": coffees,
		"count":   len(coffees),
	})
}
