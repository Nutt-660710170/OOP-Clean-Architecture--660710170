package main

import (
	"fmt"
	"log"
	"net/http"

	"backend/internal/db"
	httpdelivery "backend/delivery/http"
	sqliterepo "backend/repository/sqlite"
	"backend/usecase"
)

func main() {
	// ⚙️ Dependency Injection (DI) Layer
	// หน้าที่: Wire components together
	// ไม่มี business logic ที่นี่

	// 1️⃣ Database Layer
	// สร้าง SQLite connection และรัน migrations
	database, err := db.NewSQLiteDB("data/coffee.db")
	if err != nil {
		log.Fatalf("❌ ไม่สามารถเปิด database ได้: %v", err)
	}
	defer database.Close()

	// 2️⃣ Repository Layer (SQLite Implementation)
	// สร้าง repositories ที่เก็บข้อมูลใน SQLite
	coffeeRepo := sqliterepo.NewSQLiteCoffeeRepository(database)
	orderRepo := sqliterepo.NewSQLiteOrderRepository(database)

	// 3️⃣ Usecase Layer (Business Logic)
	// Inject repositories เข้า usecase
	// Usecase ไม่รู้ว่า repository เป็น SQLite หรือ in-memory
	orderUseCase := usecase.NewOrderUseCase(coffeeRepo, orderRepo)

	// 4️⃣ Delivery Layer (HTTP)
	// Inject usecase เข้า router
	router := httpdelivery.Router(orderUseCase)

	// 🚀 Start HTTP Server
	port := ":8080"
	fmt.Printf("🚀 Coffee Shop API เริ่มที่ http://localhost%s\n", port)
	fmt.Printf("📝 Database: data/coffee.db\n")
	fmt.Printf("📝 ลองสั่งแบบนี้:\n")
	fmt.Printf("   GET  http://localhost%s/api/coffees\n", port)
	fmt.Printf("   POST http://localhost%s/api/orders (with JSON body)\n", port)
	fmt.Printf("   GET  http://localhost%s/api/orders\n", port)
	fmt.Printf("   GET  http://localhost%s/api/orders/summary\n\n", port)

	if err := http.ListenAndServe(port, router); err != nil {
		log.Fatalf("❌ Server error: %v", err)
	}
}
