package domain

// ============ Order Status Constants ============
const (
	OrderStatusPreparing = "กำลังเตรียม ☕"
	OrderStatusReady     = "เสร็จแล้ว ✅"
	OrderStatusServed    = "เสิร์ฟแล้ว 🎉"
)

// ============ Order ID Constants ============
const (
	OrderIDPrefix = "ORD"
)

// ============ Validation Constants ============
const (
	MinOrderItems    = 1
	MinQuantity      = 1
	MaxQuantityPerItem = 100
)

// ============ Business Rules ============
// MaxOrderValue บาท
const (
	MaxOrderValue = 1000000.0
)
