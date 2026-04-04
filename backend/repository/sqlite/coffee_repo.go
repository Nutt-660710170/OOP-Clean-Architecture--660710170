package sqlite

import (
	"database/sql"
	"fmt"

	"backend/domain"
)

// SQLiteCoffeeRepository = implement CoffeeRepository interface โดยใช้ SQLite
type SQLiteCoffeeRepository struct {
	db *sql.DB
}

// NewSQLiteCoffeeRepository = สร้าง instance ใหม่
func NewSQLiteCoffeeRepository(db *sql.DB) *SQLiteCoffeeRepository {
	return &SQLiteCoffeeRepository{
		db: db,
	}
}

// FindByID = ค้นหากาแฟจาก ID
// ✅ Implement domain.CoffeeRepository interface
func (r *SQLiteCoffeeRepository) FindByID(id string) (*domain.Coffee, error) {
	// SQL query
	query := `
		SELECT id, name, price, emoji 
		FROM coffees 
		WHERE id = ?
	`

	var coffee domain.Coffee

	// ดึงข้อมูลจาก database
	err := r.db.QueryRow(query, id).Scan(
		&coffee.ID,
		&coffee.Name,
		&coffee.Price,
		&coffee.Emoji,
	)

	// ถ้าไม่เจอ
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("ไม่เจอกาแฟ ID: %s", id)
	}

	// ถ้ามี error อื่น
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	return &coffee, nil
}

// FindAll = ดึงกาแฟทั้งหมด
// ✅ Implement domain.CoffeeRepository interface
func (r *SQLiteCoffeeRepository) FindAll() ([]domain.Coffee, error) {
	// SQL query
	query := `
		SELECT id, name, price, emoji 
		FROM coffees 
		ORDER BY id ASC
	`

	// ดึงข้อมูล
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	defer rows.Close()

	// Scan ผลลัพธ์
	var coffees []domain.Coffee
	for rows.Next() {
		var coffee domain.Coffee
		if err := rows.Scan(
			&coffee.ID,
			&coffee.Name,
			&coffee.Price,
			&coffee.Emoji,
		); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		coffees = append(coffees, coffee)
	}

	// ตรวจสอบ error จากการ iterate
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return coffees, nil
}
