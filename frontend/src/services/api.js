// src/services/api.js
// API Service Layer - ที่เดียวที่รู้จัก backend API
import axios from 'axios'

const API_BASE = 'http://localhost:8080/api'

const apiClient = axios.create({
  baseURL: API_BASE,
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json',
  }
})

// ============ Response Validation ============

/**
 * Validate coffee response shape
 * @param {any} coffee - Coffee object to validate
 * @returns {boolean}
 */
function isValidCoffee(coffee) {
  return (
    coffee &&
    typeof coffee.id === 'string' &&
    typeof coffee.name === 'string' &&
    typeof coffee.emoji === 'string' &&
    typeof coffee.price === 'number' &&
    coffee.price > 0
  )
}

/**
 * Validate order response shape
 * @param {any} order - Order object to validate
 * @returns {boolean}
 */
function isValidOrder(order) {
  return (
    order &&
    typeof order.id === 'string' &&
    Array.isArray(order.items) &&
    typeof order.total === 'number' &&
    typeof order.created_at === 'string' &&
    typeof order.status === 'string'
  )
}

/**
 * Validate summary response shape
 * @param {any} summary - Summary object to validate
 * @returns {boolean}
 */
function isValidSummary(summary) {
  return (
    summary &&
    typeof summary.total_orders === 'number' &&
    typeof summary.total_revenue === 'number' &&
    typeof summary.avg_per_order === 'number'
  )
}

// ============ Coffee API ============

export const coffeeAPI = {
  // ✅ ดึงเมนูกาแฟทั้งหมด
  getAll: async () => {
    try {
      const response = await apiClient.get('/coffees')
      
      // Validate response structure
      if (!response.data || !Array.isArray(response.data.coffees)) {
        throw new Error('Invalid coffee response structure')
      }

      // Validate each coffee
      const coffees = response.data.coffees
      if (coffees.some(c => !isValidCoffee(c))) {
        throw new Error('One or more coffees have invalid structure')
      }

      return coffees
    } catch (error) {
      console.error('Error fetching coffees:', error)
      throw new Error('ไม่สามารถโหลดเมนูได้: ' + error.message)
    }
  }
}

// ============ Order API ============

export const orderAPI = {
  // ✅ สั่งกาแฟใหม่
  create: async (items) => {
    try {
      // Validate input
      if (!Array.isArray(items) || items.length === 0) {
        throw new Error('Items must be a non-empty array')
      }

      const response = await apiClient.post('/orders', { items })
      
      // Validate response
      if (!isValidOrder(response.data)) {
        throw new Error('Invalid order response structure')
      }

      return response.data
    } catch (error) {
      // Re-throw with meaningful message
      if (error.response?.data?.error) {
        throw new Error(error.response.data.error)
      }
      throw new Error('ไม่สามารถสั่งได้: ' + error.message)
    }
  },

  // ✅ ดึงประวัติออเดอร์ทั้งหมด
  getAll: async () => {
    try {
      const response = await apiClient.get('/orders')
      
      // Validate response structure
      if (!response.data || !Array.isArray(response.data.orders)) {
        throw new Error('Invalid orders response structure')
      }

      // Validate each order
      const orders = response.data.orders
      if (orders.some(o => !isValidOrder(o))) {
        throw new Error('One or more orders have invalid structure')
      }

      return orders
    } catch (error) {
      console.error('Error fetching orders:', error)
      throw new Error('ไม่สามารถโหลดประวัติได้: ' + error.message)
    }
  },

  // ✅ ดึงสรุปยอดขาย
  getSummary: async () => {
    try {
      const response = await apiClient.get('/orders/summary')
      
      // Validate response structure
      if (!isValidSummary(response.data)) {
        throw new Error('Invalid summary response structure')
      }

      return response.data
    } catch (error) {
      console.error('Error fetching summary:', error)
      throw new Error('ไม่สามารถโหลดสรุปได้: ' + error.message)
    }
  }
}

export default apiClient
    }
  },

  // ✅ ดึงสรุปยอดขาย
  getSummary: async () => {
    try {
      const response = await apiClient.get('/orders/summary')
      return response.data
    } catch (error) {
      console.error('Error fetching summary:', error)
      throw new Error('ไม่สามารถโหลดสรุปได้')
    }
  }
}

export default apiClient
