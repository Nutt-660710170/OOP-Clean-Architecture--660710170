package http

// ============ REQUEST DTOs ============
// DTO = Data Transfer Object
// ใช้เพื่อรับ/ส่งข้อมูลจากภายนอก แยกออกจาก domain model
// ทำไม? เพราะ HTTP request อาจต้องข้อมูลต่างกับ domain logic

// OrderItemRequest = รายการกาแฟ 1 อย่างในคำสั่ง (จากภายนอก)
type OrderItemRequest struct {
	CoffeeID string `json:"coffee_id"`
	Quantity int    `json:"quantity"`
}

// CreateOrderRequest = request จากผู้ใช้ สั่งเมนู
type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items"`
}

// ============ RESPONSE DTOs ============
// Response ม่อเก็บข้อมูลที่ต้องการส่งออกแบบที่สะดวก ไม่ต้องเท่า domain

// OrderItemResponse = ข้อมูลกาแฟในออเดอร์ (ส่งออก)
type OrderItemResponse struct {
	CoffeeID string  `json:"coffee_id"`
	Name     string  `json:"name"`
	Emoji    string  `json:"emoji"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
	Subtotal float64 `json:"subtotal"`
}

// OrderResponse = ข้อมูลออเดอร์ เรียบร้อย (ส่งออก)
type OrderResponse struct {
	ID        string               `json:"id"`
	Items     []OrderItemResponse  `json:"items"`
	Total     float64              `json:"total"`
	CreatedAt string               `json:"created_at"`
	Status    string               `json:"status"`
}

// OrderSummaryResponse = สรุปยอดขายทั้งหมด
type OrderSummaryResponse struct {
	TotalOrders  int     `json:"total_orders"`
	TotalRevenue float64 `json:"total_revenue"`
	AvgPerOrder  float64 `json:"avg_per_order"`
}

// ErrorResponse = response สำหรับ error
type ErrorResponse struct {
	Error string `json:"error"`
}

// CoffeeResponse = ข้อมูลกาแฟ (ส่งออก)
type CoffeeResponse struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Emoji string  `json:"emoji"`
}
