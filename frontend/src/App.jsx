// src/App.jsx
import { useState } from 'react'
import { CoffeeMenu } from './components/CoffeeMenu'
import { OrderForm } from './components/OrderForm'
import { OrderHistory } from './components/OrderHistory'
import { Summary } from './components/Summary'
import './App.css'

function App() {
  const [selectedCoffees, setSelectedCoffees] = useState([])
  const [activeTab, setActiveTab] = useState('menu')

  const handleSelectCoffee = (coffee) => {
    // ตรวจสอบว่ากาแฟนี้ถูกเลือกแล้วหรือไม่
    if (selectedCoffees.find(c => c.id === coffee.id)) {
      setSelectedCoffees(selectedCoffees.filter(c => c.id !== coffee.id))
    } else {
      setSelectedCoffees([...selectedCoffees, coffee])
    }
  }

  const handleOrderSuccess = (order) => {
    // เคลียร์การเลือกหลังจากสั่งสำเร็จ
    setSelectedCoffees([])
    // เปลี่ยนไปแท็บประวัติ
    setActiveTab('history')
  }

  return (
    <div className="app">
      <header className="app-header">
        <h1>☕ Coffee Shop API Demo</h1>
        <p>Clean Architecture + React + Vite</p>
      </header>

      <div className="tabs">
        <button
          className={`tab ${activeTab === 'menu' ? 'active' : ''}`}
          onClick={() => setActiveTab('menu')}
        >
          เมนู
        </button>
        <button
          className={`tab ${activeTab === 'order' ? 'active' : ''}`}
          onClick={() => setActiveTab('order')}
        >
          สั่งเมนู ({selectedCoffees.length})
        </button>
        <button
          className={`tab ${activeTab === 'history' ? 'active' : ''}`}
          onClick={() => setActiveTab('history')}
        >
          ประวัติ
        </button>
        <button
          className={`tab ${activeTab === 'summary' ? 'active' : ''}`}
          onClick={() => setActiveTab('summary')}
        >
          สรุป
        </button>
      </div>

      <main className="app-content">
        {activeTab === 'menu' && (
          <CoffeeMenu onSelectCoffee={handleSelectCoffee} />
        )}

        {activeTab === 'order' && (
          <OrderForm
            selectedCoffees={selectedCoffees}
            onOrderSuccess={handleOrderSuccess}
          />
        )}

        {activeTab === 'history' && (
          <OrderHistory />
        )}

        {activeTab === 'summary' && (
          <Summary />
        )}
      </main>

      <footer className="app-footer">
        <p>Backend API: http://localhost:8080</p>
      </footer>
    </div>
  )
}

export default App
