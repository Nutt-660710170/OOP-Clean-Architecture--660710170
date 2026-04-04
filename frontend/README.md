# 🎨 Frontend Architecture

## Project Structure

```
frontend/
├── index.html                # Entry point
├── package.json              # Dependencies
├── vite.config.js            # Vite configuration
├── src/
│   ├── main.jsx              # React root entry
│   ├── App.jsx               # Main app component (routing)
│   ├── App.css               # App container styles
│   ├── index.css             # Global styles
│   │
│   ├── services/             # 🔌 API Layer (Single Responsibility)
│   │   └── api.js            # Only place that knows backend API
│   │
│   ├── hooks/                # 📌 Custom Hooks (Business Logic)
│   │   ├── useCoffees.js     # Fetch coffees logic
│   │   └── useOrders.js      # Fetch/manage orders logic
│   │
│   ├── components/           # 🎨 UI Components (Presentation)
│   │   ├── CoffeeMenu.jsx    # Display coffees
│   │   ├── OrderForm.jsx     # Create order form
│   │   ├── OrderHistory.jsx  # List orders
│   │   └── Summary.jsx       # Show statistics
│   │
│   └── styles/               # 🎨 Component Styles
│       ├── CoffeeMenu.css
│       ├── OrderForm.css
│       ├── OrderHistory.css
│       └── Summary.css
```

---

## 🏗️ Architecture Flow

```
┌─────────────────────────────────────┐
│         User Interaction            │
│    (Click button, submit form)      │
└────────────────┬────────────────────┘
                 │
                 ▼
        ┌─────────────────┐
        │  UI Components  │ ← Presentation only
        │ (JSX)           │   No API calls directly
        │                 │   No business logic
        └────────┬────────┘
                 │ Use hooks
                 ▼
        ┌─────────────────┐
        │ Custom Hooks    │ ← Business Logic
        │ (useCoffees)    │   State management
        │ (useOrders)     │   Data fetching logic
        └────────┬────────┘
                 │ Call API
                 ▼
        ┌─────────────────┐
        │ API Service     │ ← Single source of truth for API
        │ (services/api)  │   All HTTP calls here
        │                 │   Error handling
        └────────┬────────┘
                 │ HTTP
                 ▼
        ┌─────────────────┐
        │  Backend API    │
        │ (Go + SQLite)   │
        └─────────────────┘
```

---

## 🔌 API Service Layer (`src/services/api.js`)

**หน้าที่:** เพียงที่เดียวที่รู้จัก backend API
- ✅ All API calls centralized
- ✅ Error handling here
- ✅ Easy to change API endpoint
- ✅ Easy to mock for testing

```javascript
export const coffeeAPI = {
  getAll: async () => { /* GET /api/coffees */ }
}

export const orderAPI = {
  create: async (items) => { /* POST /api/orders */ }
  getAll: async () => { /* GET /api/orders */ }
  getSummary: async () => { /* GET /api/orders/summary */ }
}
```

---

## 📌 Custom Hooks (`src/hooks/`)

**หน้าที่:** บริหารจัดการ state และ data fetching logic

### `useCoffees()`
```javascript
const { coffees, loading, error } = useCoffees()
```
- Fetch coffees on component mount
- Manage loading/error states

### `useOrders()`
```javascript
const { orders, loading, error, refetch } = useOrders()
```
- Fetch all orders
- Support manual refresh

### `useSummary()`
```javascript
const { summary, loading, error, refetch } = useSummary()
```
- Fetch and calculate summary

---

## 🎨 UI Components (`src/components/`)

**หน้าที่:** Display data only, no logic

### `CoffeeMenu.jsx`
- Display coffee list
- Handle selection
- Call handler function passed as prop

### `OrderForm.jsx`
- Show selected coffees
- Input quantity
- Call API on submit
- Show success/error message

### `OrderHistory.jsx`
- Display all orders
- Auto-refresh option
- Show order details

### `Summary.jsx`
- Show statistics cards
- Manual refresh button

---

## 🔄 Data Flow Example: "Create Order"

```
1. User clicks "ส่งออเดอร์" button
   ↓
2. OrderForm.jsx → handleSubmit()
   ↓
3. Call orderAPI.create(items)
   ↓
4. services/api.js → POST /api/orders
   ↓
5. Backend processes & returns order
   ↓
6. OrderForm shows success message
   ↓
7. Clear selected coffees
   ↓
8. Redirect to order history
```

---

## ✅ Separation of Concerns

| Layer | Responsibility | Example |
|-------|----------------|---------|
| **Components** | Render UI only | Show coffee grid |
| **Hooks** | Manage state & logic | useCoffees() |
| **API Service** | HTTP communication | coffeeAPI.getAll() |
| **Backend** | Business logic | OrderUseCase |

**NO business logic in components!** ✅

---

## 🚀 Setup & Run

```bash
cd frontend

# Install dependencies
npm install

# Development server (http://localhost:5173)
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview
```

### Environment Setup
- Backend must be running on `http://localhost:8080`
- Vite proxy automatically forwards `/api` requests

---

## 📦 Dependencies

- **React 18** - UI framework
- **Vite** - Build tool & dev server
- **Axios** - HTTP client

---

## 🧪 Testing Would Be Easy

Since API is in `services/api.js`:
```javascript
// For unit tests, mock the API service
jest.mock('../services/api', () => ({
  coffeeAPI: {
    getAll: jest.fn(() => Promise.resolve([...]))
  }
}))

// Components don't change!
```

---

## 📱 Responsive Design

All components are mobile-friendly with CSS media queries ✅

---

## 🎯 Key Principles

1. **Single Responsibility** - Each component/hook has one job
2. **Separation of Concerns** - API layer, business logic, UI separated
3. **DRY (Don't Repeat Yourself)** - Hooks prevent code duplication
4. **Testability** - Easy to test since logic is in hooks & services
5. **Maintainability** - Changes to one layer don't affect others

**Frontend Clean Architecture ✅**
