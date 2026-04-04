package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	"backend/domain"
)

// SQLiteOrderRepository = implement OrderRepository interface โดยใช้ SQLite
type SQLiteOrderRepository struct {
	db *sql.DB
}

// NewSQLiteOrderRepository = สร้าง instance ใหม่
func NewSQLiteOrderRepository(db *sql.DB) *SQLiteOrderRepository {
	return &SQLiteOrderRepository{
		db: db,
	}
}

// Save = บันทึกออเดอร์ลงฐานข้อมูล
// ✅ Implement domain.OrderRepository interface
func (r *SQLiteOrderRepository) Save(order *domain.Order) error {
	// ใช้ transaction เพื่อให้ข้อมูล consistent
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction error: %w", err)
	}
	defer tx.Rollback()

	// 1️⃣ Insert order
	insertOrderQuery := `
		INSERT INTO orders (id, total, status, created_at)
		VALUES (?, ?, ?, ?)
	`

	_, err = tx.Exec(insertOrderQuery,
		order.ID,
		order.Total,
		order.Status,
		order.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert order error: %w", err)
	}

	// 2️⃣ Insert order items
	insertItemQuery := `
		INSERT INTO order_items (order_id, coffee_id, quantity)
		VALUES (?, ?, ?)
	`

	for _, item := range order.Items {
		_, err := tx.Exec(insertItemQuery,
			order.ID,
			item.Coffee.ID,
			item.Quantity,
		)
		if err != nil {
			return fmt.Errorf("insert order item error: %w", err)
		}
	}

	// 3️⃣ Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction error: %w", err)
	}

	return nil
}

// FindByID = ค้นหาออเดอร์จาก ID
// ✅ Implement domain.OrderRepository interface
func (r *SQLiteOrderRepository) FindByID(id string) (*domain.Order, error) {
	// Query order
	orderQuery := `
		SELECT id, total, status, created_at
		FROM orders
		WHERE id = ?
	`

	var order domain.Order

	err := r.db.QueryRow(orderQuery, id).Scan(
		&order.ID,
		&order.Total,
		&order.Status,
		&order.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("ไม่เจอออเดอร์ ID: %s", id)
	}

	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	// Query order items
	itemsQuery := `
		SELECT oi.coffee_id, c.name, c.price, c.emoji, oi.quantity
		FROM order_items oi
		JOIN coffees c ON oi.coffee_id = c.id
		WHERE oi.order_id = ?
	`

	rows, err := r.db.Query(itemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("query items error: %w", err)
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		err := rows.Scan(
			&item.Coffee.ID,
			&item.Coffee.Name,
			&item.Coffee.Price,
			&item.Coffee.Emoji,
			&item.Quantity,
		)
		if err != nil {
			return nil, fmt.Errorf("scan item error: %w", err)
		}
		items = append(items, item)
	}

	order.Items = items
	return &order, nil
}

// FindAll = ดึงออเดอร์ทั้งหมด
// ✅ Implement domain.OrderRepository interface
func (r *SQLiteOrderRepository) FindAll() ([]domain.Order, error) {
	// Query all orders
	orderQuery := `
		SELECT id, total, status, created_at
		FROM orders
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(orderQuery)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		var order domain.Order
		err := rows.Scan(
			&order.ID,
			&order.Total,
			&order.Status,
			&order.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan order error: %w", err)
		}

		// Query items สำหรับออเดอร์นี้
		itemsQuery := `
			SELECT oi.coffee_id, c.name, c.price, c.emoji, oi.quantity
			FROM order_items oi
			JOIN coffees c ON oi.coffee_id = c.id
			WHERE oi.order_id = ?
		`

		itemRows, err := r.db.Query(itemsQuery, order.ID)
		if err != nil {
			return nil, fmt.Errorf("query items error: %w", err)
		}
		defer itemRows.Close()

		var items []domain.OrderItem
		for itemRows.Next() {
			var item domain.OrderItem
			err := itemRows.Scan(
				&item.Coffee.ID,
				&item.Coffee.Name,
				&item.Coffee.Price,
				&item.Coffee.Emoji,
				&item.Quantity,
			)
			if err != nil {
				return nil, fmt.Errorf("scan item error: %w", err)
			}
			items = append(items, item)
		}

		order.Items = items
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return orders, nil
}
