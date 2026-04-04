// src/components/Summary.jsx
import { useSummary } from '../hooks/useOrders'
import '../styles/Summary.css'

export const Summary = () => {
  const { summary, loading, error, refetch } = useSummary()

  if (loading) return <div className="loading">กำลังโหลดสรุป...</div>
  if (error) return <div className="error">❌ {error}</div>

  if (!summary) return <div className="empty-message">ยังไม่มีข้อมูล</div>

  return (
    <div className="summary">
      <h2>📊 สรุปยอดขาย</h2>
      <div className="summary-cards">
        <div className="summary-card">
          <div className="summary-label">จำนวนออเดอร์</div>
          <div className="summary-value">{summary.total_orders}</div>
        </div>
        <div className="summary-card">
          <div className="summary-label">รายได้รวม</div>
          <div className="summary-value">{summary.total_revenue.toFixed(2)} บาท</div>
        </div>
        <div className="summary-card">
          <div className="summary-label">เฉลี่ยต่อออเดอร์</div>
          <div className="summary-value">{summary.avg_per_order.toFixed(2)} บาท</div>
        </div>
      </div>
      <button onClick={refetch} className="btn-refresh">
        🔄 รีเฟรช
      </button>
    </div>
  )
}
