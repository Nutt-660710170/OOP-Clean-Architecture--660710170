package db

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"

	_ "github.com/mattn/go-sqlite3"
)

// NewSQLiteDB = เปิดการเชื่อมต่อกับ SQLite และรันการ migrate
func NewSQLiteDB(dbPath string) (*sql.DB, error) {
	// 1️⃣ Create database directory if not exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("ไม่สามารถสร้างโฟลเดอร์ได้: %w", err)
	}

	// 2️⃣ เปิดการเชื่อมต่อ SQLite
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("ไม่สามารถเปิด SQLite ได้: %w", err)
	}

	// 3️⃣ ทดสอบการเชื่อมต่อ
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ไม่สามารถเชื่อมต่อ SQLite ได้: %w", err)
	}

	// 4️⃣ รันการ migrate
	if err := runMigrations(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("ไม่สามารถรัน migrations ได้: %w", err)
	}

	return db, nil
}

// runMigrations = อ่านและรันไฟล์ SQL migration
func runMigrations(db *sql.DB) error {
	// ค้นหาไฟล์ migration ใน database/migrations folder
	migrationsDir := "database/migrations"

	// อ่านไฟล์ในโฟลเดอร์
	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		// ถ้าไม่มีโฟลเดอร์ ให้ข้าม (อาจเป็น development environment)
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("ไม่สามารถอ่าน migrations directory ได้: %w", err)
	}

	// เรียง migration files ตามลำดับ
	var sqlFiles []string
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".sql" {
			sqlFiles = append(sqlFiles, f.Name())
		}
	}
	sort.Strings(sqlFiles)

	// รันทีละไฟล์
	for _, filename := range sqlFiles {
		filePath := filepath.Join(migrationsDir, filename)

		// อ่านไฟล์ SQL
		content, err := ioutil.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("ไม่สามารถอ่าน %s ได้: %w", filename, err)
		}

		// รัน SQL
		if _, err := db.Exec(string(content)); err != nil {
			return fmt.Errorf("ไม่สามารถรัน %s ได้: %w", filename, err)
		}

		fmt.Printf("✅ Migration: %s\n", filename)
	}

	return nil
}

// CloseDB = ปิดการเชื่อมต่อ database
func CloseDB(db *sql.DB) error {
	return db.Close()
}
