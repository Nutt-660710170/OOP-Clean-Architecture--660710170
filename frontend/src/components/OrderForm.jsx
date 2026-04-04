// src/components/OrderForm.jsx
import { useState } from 'react'
import { orderAPI } from '../services/api'
import '../styles/OrderForm.css'

export const OrderForm = ({ selectedCoffees, onOrderSuccess }) => {
  const [quantities, setQuantities] = useState({})
  const [submitting, setSubmitting] = useState(false)
  const [message, setMessage] = useState(null)

  const handleQuantityChange = (coffeeId, value) => {
    setQuantities({
      ...quantities,
      [coffeeId]: Math.max(1, parseInt(value) || 1)
    })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setMessage(null)

    // สร้าง items array
    const items = selectedCoffees.map((coffee) => ({
      coffee_id: coffee.id,
      quantity: quantities[coffee.id] || 1
    }))

    if (items.length === 0) {
      setMessage({ type: 'error', text: 'กรุณาเลือกกาแฟก่อน' })
      return
    }

    try {
      setSubmitting(true)
      const order = await orderAPI.create(items)

      setMessage({
        type: 'success',
        text: `✅ สั่งสำเร็จ! หมายเลขออเดอร์: ${order.id}`
      })

      // Reset form
      setQuantities({})
      onOrderSuccess?.(order)
    } catch (error) {
      setMessage({ type: 'error', text: `❌ ${error.message}` })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="order-form">
      <h2>📝 ฟอร์มสั่งเมนู</h2>

      {selectedCoffees.length === 0 ? (
        <p className="empty-message">ยังไม่มีการเลือกกาแฟ</p>
      ) : (
        <form onSubmit={handleSubmit}>
          <div className="order-items">
            {selectedCoffees.map((coffee) => (
              <div key={coffee.id} className="order-item">
                <div className="item-info">
                  <span className="item-emoji">{coffee.emoji}</span>
                  <div>
                    <div className="item-name">{coffee.name}</div>
                    <div className="item-price">{coffee.price.toFixed(2)} บาท</div>
                  </div>
                </div>
                <input
                  type="number"
                  min="1"
                  value={quantities[coffee.id] || 1}
                  onChange={(e) => handleQuantityChange(coffee.id, e.target.value)}
                  className="quantity-input"
                />
              </div>
            ))}
          </div>

          {message && (
            <div className={`message ${message.type}`}>
              {message.text}
            </div>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="btn-submit"
          >
            {submitting ? 'กำลังส่ง...' : '✅ ส่งออเดอร์'}
          </button>
        </form>
      )}
    </div>
  )
}
