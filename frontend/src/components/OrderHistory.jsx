// src/components/OrderHistory.jsx
import { useState, useEffect } from 'react'
import { useOrders } from '../hooks/useOrders'
import '../styles/OrderHistory.css'

export const OrderHistory = () => {
  const { orders, loading, error, refetch } = useOrders()
  const [refreshInterval, setRefreshInterval] = useState(null)

  useEffect(() => {
    // Auto-refresh every 5 seconds
    if (refreshInterval) {
      const interval = setInterval(refetch, 5000)
      return () => clearInterval(interval)
    }
  }, [refreshInterval, refetch])

  if (loading) return <div className="loading">กำลังโหลดประวัติ...</div>
  if (error) return <div className="error">❌ {error}</div>

  return (
    <div className="order-history">
      <h2>📋 ประวัติออเดอร์</h2>

      <div className="controls">
        <label className="checkbox">
          <input
            type="checkbox"
            checked={!!refreshInterval}
            onChange={(e) => setRefreshInterval(e.target.checked ? true : null)}
          />
          Auto-refresh
        </label>
        <button onClick={refetch} className="btn-small">
          🔄 รีเฟรช
        </button>
      </div>

      {orders.length === 0 ? (
        <p className="empty-message">ยังไม่มีออเดอร์</p>
      ) : (
        <div className="orders-list">
          {orders.map((order) => (
            <div key={order.id} className="order-card">
              <div className="order-header">
                <div className="order-id">{order.id}</div>
                <div className="order-status">{order.status}</div>
              </div>

              <div className="order-items">
                {order.items.map((item, idx) => (
                  <div key={idx} className="order-line">
                    <span className="emoji">{item.emoji}</span>
                    <span className="name">{item.name}</span>
                    <span className="qty">x{item.quantity}</span>
                    <span className="subtotal">{item.subtotal.toFixed(2)} บาท</span>
                  </div>
                ))}
              </div>

              <div className="order-footer">
                <div className="order-total">
                  รวม: {order.total.toFixed(2)} บาท
                </div>
                <div className="order-date">
                  {new Date(order.created_at).toLocaleString('th-TH')}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
