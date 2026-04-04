// usecase/order_usecase.go
// ชั้นสมอง ตัดสินใจทางธุรกิจทั้งหมด
// รับ "สัญญา" (interface) ไม่ใช่ตัวจริง นี่คือ Dependency Inversion

package usecase

import (
	"backend/domain"
	"fmt"
	"sync/atomic"
	"time"
)

// Request/Response Objects

// OrderItemRequest = ข้อมูลที่รับเข้ามาจากภายนอก (Handler ส่งมา)
type OrderItemRequest struct {
	CoffeeID string
	Quantity int
}

// OrderRequest = ข้อมูล request ทั้งหมดของ 1 ออเดอร์
type OrderRequest struct {
	Items []OrderItemRequest
}

// Use Case

// OrderUseCase = สมองของร้านกาแฟ รู้จักแค่ "สัญญา" ไม่รู้จัก "ตัวจริง"
type OrderUseCase struct {
	coffeeRepo   domain.CoffeeRepository // สัญญา ไม่ใช่ตัวจริง
	orderRepo    domain.OrderRepository  // สัญญา ไม่ใช่ตัวจริง
	orderCounter int64                   // Thread-safe counter (atomic)
}

// NewOrderUseCase สร้าง use case ใหม่
// รับ interface → ไม่สนว่า repo จริงๆ คืออะไร
func NewOrderUseCase(
	cr domain.CoffeeRepository,
	or domain.OrderRepository,
) *OrderUseCase {
	return &OrderUseCase{
		coffeeRepo:   cr,
		orderRepo:    or,
		orderCounter: 0,
	}
}

// Business Logic

// GetMenu ดึงเมนูกาแฟทั้งหมด
func (uc *OrderUseCase) GetMenu() ([]domain.Coffee, error) {
	return uc.coffeeRepo.FindAll()
}

// PlaceOrder สั่งกาแฟ นี่คือ "กฎธุรกิจ" หลัก
func (uc *OrderUseCase) PlaceOrder(req OrderRequest) (*domain.Order, error) {
	// กฎ 1 ออเดอร์ต้องมีสินค้า
	if len(req.Items) < domain.MinOrderItems {
		return nil, domain.NewValidationError(
			"ออเดอร์ต้องมีสินค้าอย่างน้อย %d อย่าง",
			domain.MinOrderItems,
		)
	}

	var items []domain.OrderItem

	for _, reqItem := range req.Items {
		// กฎ 2 จำนวนต้องมากกว่า 0
		if reqItem.Quantity < domain.MinQuantity {
			return nil, domain.NewValidationError(
				"จำนวนต้องมากกว่า %d",
				domain.MinQuantity,
			)
		}

		// กฎ 3 จำนวนไม่ควรเกินสมควร
		if reqItem.Quantity > domain.MaxQuantityPerItem {
			return nil, domain.NewValidationError(
				"จำนวนต่อรายการไม่ควรเกิน %d",
				domain.MaxQuantityPerItem,
			)
		}

		// ค้นหากาแฟ (ถ้าไม่เจอ → error)
		coffee, err := uc.coffeeRepo.FindByID(reqItem.CoffeeID)
		if err != nil {
			return nil, domain.NewNotFoundError("coffee", reqItem.CoffeeID)
		}

		items = append(items, domain.OrderItem{
			Coffee:   *coffee,
			Quantity: reqItem.Quantity,
		})
	}

	// สร้างออเดอร์ด้วยการนับที่ thread-safe
	atomic.AddInt64(&uc.orderCounter, 1)
	orderID := fmt.Sprintf("%s-%06d", domain.OrderIDPrefix, atomic.LoadInt64(&uc.orderCounter))

	order := &domain.Order{
		ID:        orderID,
		Items:     items,
		CreatedAt: time.Now(),
		Status:    domain.OrderStatusPreparing,
	}

	// ใช้กฎธุรกิจจาก domain
	order.Calculate()

	// กฎ 4 ยอดรวมไม่ควรเกินสมควร
	if order.Total > domain.MaxOrderValue {
		return nil, domain.NewValidationError(
			"ยอดรวมเกิน %.2f บาท",
			domain.MaxOrderValue,
		)
	}

	// บันทึก
	if err := uc.orderRepo.Save(order); err != nil {
		return nil, domain.NewDatabaseError("บันทึกออเดอร์ไม่ได้: %w", err)
	}

	return order, nil
}

// GetAllOrders ดึงออเดอร์ทั้งหมด
func (uc *OrderUseCase) GetAllOrders() ([]domain.Order, error) {
	return uc.orderRepo.FindAll()
}

// GetOrderSummary สรุปยอดขายทั้งหมด
func (uc *OrderUseCase) GetOrderSummary() (totalOrders int, totalRevenue float64, err error) {
	orders, err := uc.orderRepo.FindAll()
	if err != nil {
		return 0, 0, err
	}
	for _, o := range orders {
		totalOrders++
		totalRevenue += o.Total
	}
	return
}