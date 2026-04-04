package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"backend/domain"
	"backend/usecase"
)

// OrderHandler = อันรับส่งข้อมูล HTTP สำหรับออเดอร์
type OrderHandler struct {
	orderUseCase *usecase.OrderUseCase
}

// NewOrderHandler สร้าง handler ใหม่
func NewOrderHandler(uc *usecase.OrderUseCase) *OrderHandler {
	return &OrderHandler{
		orderUseCase: uc,
	}
}

// CreateOrder = Handler สำหรับ POST /orders
// ✅ Parse JSON → เรียก usecase → แปลง domain เป็น response
// ✅ Syntax check: JSON structure validation only
// ✅ Business validation: delegated to usecase
// ✅ Error discrimination: return appropriate HTTP status codes
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// 1️⃣ Parse JSON จาก request
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Syntax validation: JSON ผิดหรือ structure ผิด
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: fmt.Sprintf("JSON ไม่ถูกต้อง: %v", err),
		})
		return
	}

	// 2️⃣ แปลง request DTO เป็น usecase request
	usecaseReq := usecase.OrderRequest{
		Items: make([]usecase.OrderItemRequest, len(req.Items)),
	}
	for i, item := range req.Items {
		usecaseReq.Items[i] = usecase.OrderItemRequest{
			CoffeeID: item.CoffeeID,
			Quantity: item.Quantity,
		}
	}

	// 3️⃣ เรียก usecase ให้ทำ business logic
	order, err := h.orderUseCase.PlaceOrder(usecaseReq)

	// 4️⃣ Error discrimination: ตอบ error ต่างกันตามประเภท
	if err != nil {
		w.Header().Set("Content-Type", "application/json")

		// ⚠️ ตรวจสอบประเภท error และตอบด้วย HTTP status code ที่เหมาะสม
		switch err.(type) {
		case *domain.ValidationError:
			// 400 Bad Request: Business rule violation
			w.WriteHeader(http.StatusBadRequest)

		case *domain.NotFoundError:
			// 404 Not Found: Resource ไม่มี
			w.WriteHeader(http.StatusNotFound)

		case *domain.ConflictError:
			// 409 Conflict: Resource already exists
			w.WriteHeader(http.StatusConflict)

		case *domain.DatabaseError:
			// 500 Internal Server Error: Database problem
			w.WriteHeader(http.StatusInternalServerError)

		default:
			// 422 Unprocessable Entity: Other errors
			w.WriteHeader(http.StatusUnprocessableEntity)
		}

		json.NewEncoder(w).Encode(ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	// 5️⃣ แปลง domain model เป็น response DTO
	response := h.orderToResponse(order)

	// 6️⃣ ส่ง response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	json.NewEncoder(w).Encode(response)
}

// GetOrders = Handler สำหรับ GET /orders
func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	// 1️⃣ เรียก usecase ดึงออเดอร์ทั้งหมด
	orders, err := h.orderUseCase.GetAllOrders()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: fmt.Sprintf("ไม่สามารถดึงข้อมูลได้: %v", err),
		})
		return
	}

	// 2️⃣ แปลง domain models เป็น response DTOs
	responses := make([]OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = h.orderToResponse(&order)
	}

	// 3️⃣ ส่ง response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"orders": responses,
		"count":  len(responses),
	})
}

// GetSummary = Handler สำหรับ GET /summary
// สรุปยอดขายทั้งหมด
func (h *OrderHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	// 1️⃣ เรียก usecase คำนวณสรุป
	totalOrders, totalRevenue, err := h.orderUseCase.GetOrderSummary()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: fmt.Sprintf("ไม่สามารถคำนวณสรุปได้: %v", err),
		})
		return
	}

	// 2️⃣ คำนวณค่าเฉลี่ย
	avgPerOrder := 0.0
	if totalOrders > 0 {
		avgPerOrder = totalRevenue / float64(totalOrders)
	}

	// 3️⃣ สร้าง response
	response := OrderSummaryResponse{
		TotalOrders:  totalOrders,
		TotalRevenue: totalRevenue,
		AvgPerOrder:  avgPerOrder,
	}

	// 4️⃣ ส่ง response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ============ Helper Methods ============

// orderToResponse = แปลง domain.Order เป็น OrderResponse DTO
func (h *OrderHandler) orderToResponse(order *domain.Order) OrderResponse {
	itemResponses := make([]OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		subtotal := item.Coffee.Price * float64(item.Quantity)
		itemResponses[i] = OrderItemResponse{
			CoffeeID: item.Coffee.ID,
			Name:     item.Coffee.Name,
			Emoji:    item.Coffee.Emoji,
			Price:    item.Coffee.Price,
			Quantity: item.Quantity,
			Subtotal: subtotal,
		}
	}

	return OrderResponse{
		ID:        order.ID,
		Items:     itemResponses,
		Total:     order.Total,
		CreatedAt: order.CreatedAt.Format(time.RFC3339),
		Status:    order.Status,
	}
}
