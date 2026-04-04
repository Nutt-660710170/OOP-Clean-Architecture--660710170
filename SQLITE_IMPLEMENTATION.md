## 📊 SQLite Repository Implementation

### สิ่งที่สร้าง

#### 1. Migration Files
- **database/migrations/001_init.sql** - สร้างตารางหลัก (coffees, orders, order_items)
- **database/migrations/002_seed_coffees.sql** - เพิ่มข้อมูลกาแฟตัวอย่าง

#### 2. Database Layer
- **backend/internal/db/sqlite.go** - Initialize SQLite, run migrations

#### 3. Repository Layer (SQLite Implementation)
- **backend/repository/sqlite/coffee_repo.go** - CoffeeRepository impl
- **backend/repository/sqlite/order_repo.go** - OrderRepository impl

---

### 🏗️ Dependency Flow

```
┌─────────────────────────────────────────────┐
│            cmd/api/main.go                  │
│     (เลือกใช้ repository ไหน)              │
└────────────────┬────────────────────────────┘
                 │
        ┌────────▼────────┐
        │ SQLite Init     │
        │ (internal/db)   │
        └────────┬────────┘
                 │
        ┌────────▼────────────────┐
        │ SQLite Repositories     │
        │ (repository/sqlite/)    │
        │ - CoffeeRepository      │
        │ - OrderRepository       │
        └────────┬────────────────┘
                 │
        ┌────────▼────────────┐
        │ Domain Interfaces   │
        │ (domain/)           │
        │ - CoffeeRepository  │
        │ - OrderRepository   │
        └────────┬────────────┘
                 │
        ┌────────▼────────────┐
        │ Usecase             │
        │ (usecase/)          │
        │ OrderUseCase        │
        └────────┬────────────┘
                 │
        ┌────────▼────────────┐
        │ Handlers            │
        │ (delivery/http/)    │
        │ - CoffeeHandler     │
        │ - OrderHandler      │
        └─────────────────────┘
```

---

### 🔄 Data Flow: POST /orders

```
1. HTTP Request (JSON)
   ↓
2. CoffeeHandler.CreateOrder()
   - Parse JSON → CreateOrderRequest DTO
   - Basic validation (items not empty)
   ↓
3. OrderUseCase.PlaceOrder()
   - Business validation (coffee exists, quantity > 0)
   - Call coffeeRepo.FindByID() ← SQLite Query
   - Calculate total
   - Call orderRepo.Save() ← SQLite Insert (transaction)
   ↓
4. SQLiteOrderRepository.Save()
   - Begin transaction
   - INSERT order
   - INSERT order_items
   - Commit
   ↓
5. Response (OrderResponse DTO)
   - Convert domain.Order to OrderResponse
   - Return JSON
```

---

### ✅ ไม่เปลี่ยน Interface

**Domain Layer (ไม่เปลี่ยน):**
```go
type CoffeeRepository interface {
    FindByID(id string) (*Coffee, error)
    FindAll() ([]Coffee, error)
}

type OrderRepository interface {
    Save(order *Order) error
    FindByID(id string) (*Order, error)
    FindAll() ([]Order, error)
}
```

**Implementation ต่างกันได้:**
- ❌ `repository/in_memory.go` - เก็บในหน่วยความจำ (mock)
- ✅ `repository/sqlite/coffee_repo.go` - SQLite
- ♀️ (Future) `repository/postgres/coffee_repo.go` - PostgreSQL
- ♀️ (Future) `repository/mysql/coffee_repo.go` - MySQL

---

### 🔑 Key Points

1. **SQL อยู่ใน Repository Layer** ✅
   - Handler ไม่มี SQL
   - Usecase ไม่รู้จัก SQL
   - Dependency Inversion ✓

2. **No Changes to Usecase** ✅
   - Usecase ใช้ interface `domain.CoffeeRepository`
   - ไม่ต้องแก้ `usecase/order_usecase.go`
   - Plug & Play repository implementation

3. **Helper Functions** ✅
   - SQLite repositories มี mapping logic ที่ชัดเจน
   - Convert database rows ↔️ domain models
   - Error handling ที่ดี

4. **Transactions** ✅
   - `orderRepo.Save()` ใช้ transaction
   - Consistency กรณีมี multiple items

---

### 📝 Usage in main.go

```go
// สร้าง database connection
db, err := db.NewSQLiteDB("data/coffee.db")
defer db.Close()

// เลือก repository - SQLite
coffeeRepo := sqlite.NewSQLiteCoffeeRepository(db)
orderRepo := sqlite.NewSQLiteOrderRepository(db)

// Usecase ไม่รู้ว่ามาจากไหน (SQL or Memory)
orderUseCase := usecase.NewOrderUseCase(coffeeRepo, orderRepo)

// Handler
router := http.Router(orderUseCase)
```

**เปลี่ยนเป็น In-Memory ได้ง่ง:**
```go
// coffeeRepo := repository.NewInMemoryCoffeeRepository()
// orderRepo := repository.NewInMemoryOrderRepository()
```

---

### 🎯 สรุป

| Layer | หน้าที่ | ตัวอย่าง |
|-------|--------|---------|
| **cmd** | Main, DI setup | main.go |
| **delivery/http** | HTTP parsing, format | CoffeeHandler |
| **usecase** | Business logic | PlaceOrder() |
| **domain** | Business rules, interfaces | Order, OrderItem |
| **repository** | Data access | SQLiteCoffeeRepository |
| **internal/db** | Database setup | sqlite.go |
| **database** | SQL migrations | 001_init.sql |

Clean Architecture ✅ - Each layer ทำหน้าที่เพียงอย่างเดียว!
