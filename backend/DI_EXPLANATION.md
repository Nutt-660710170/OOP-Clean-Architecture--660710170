## 📋 Dependency Injection Flow

```
main.go (Wiring Layer)
    ↓
    ├─→ internal/db/sqlite.go (Database Setup)
    │   └─→ database/migrations/ (SQL Schema)
    │
    ├─→ repository/sqlite/ (Repository Implementation)
    │   ├─→ CoffeeRepository (implements domain.CoffeeRepository)
    │   └─→ OrderRepository (implements domain.OrderRepository)
    │
    ├─→ usecase/order_usecase.go (Business Logic)
    │   └─→ Receives: CoffeeRepository, OrderRepository interfaces
    │       (ไม่รู้ว่ามาจาก SQLite หรือ in-memory)
    │
    └─→ delivery/http/router.go (HTTP Handler Setup)
        └─→ Receives: OrderUseCase
            └─→ Wires handlers และ เสร็จ
```

### 🔄 Component Interaction

**1. Database Layer** (internal/db/sqlite.go)
- สร้าง SQL.DB connection
- รัน migrations อัตโนมัติ

**2. Repository Layer** (repository/sqlite/)
- Implement domain interfaces
- Execute SQL queries
- Map database rows ↔️ domain models

**3. Usecase Layer** (usecase/order_usecase.go)
- Contain business logic
- Use repositories via interface (dependency inversion)
- No knowledge of database implementation

**4. Delivery Layer** (delivery/http/)
- Parse HTTP requests
- Call usecase methods
- Format HTTP responses
- No business logic

---

## ✅ Plug & Play Repositories

ถ้าต้องการเปลี่ยนจาก SQLite เป็น PostgreSQL:

```go
// เปลี่ยนแค่บรรทัด 2 บรรทัดนี้
// coffeeRepo := sqliterepo.NewSQLiteCoffeeRepository(database)
// orderRepo := sqliterepo.NewSQLiteOrderRepository(database)

// เป็น:
coffeeRepo := pgrepo.NewPostgresCoffeeRepository(database)
orderRepo := pgrepo.NewPostgresOrderRepository(database)

// Usecase และ Handler ไม่ต้องแก้เลย!
```

---

## 🎯 Single Responsibility

| File | ความรับผิดชอบ |
|------|------------|
| **main.go** | DI, wire components |
| **internal/db/sqlite.go** | Database connection |
| **repository/sqlite/** | Data access logic |
| **usecase/** | Business logic |
| **delivery/http/** | HTTP protocol handling |
| **domain/** | Business rules, interfaces |

Clean Architecture ✅
