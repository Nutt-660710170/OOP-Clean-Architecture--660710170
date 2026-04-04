// src/components/CoffeeMenu.jsx
import { useCoffees } from '../hooks/useCoffees'
import '../styles/CoffeeMenu.css'

export const CoffeeMenu = ({ onSelectCoffee }) => {
  const { coffees, loading, error } = useCoffees()

  if (loading) return <div className="loading">กำลังโหลดเมนู...</div>
  if (error) return <div className="error">❌ {error}</div>

  return (
    <div className="coffee-menu">
      <h2>☕ เมนูกาแฟ</h2>
      <div className="coffee-grid">
        {coffees.map((coffee) => (
          <div
            key={coffee.id}
            className="coffee-card"
            onClick={() => onSelectCoffee(coffee)}
          >
            <div className="coffee-emoji">{coffee.emoji}</div>
            <div className="coffee-name">{coffee.name}</div>
            <div className="coffee-price">{coffee.price.toFixed(2)} บาท</div>
            <button className="btn-select">เลือก</button>
          </div>
        ))}
      </div>
    </div>
  )
}
