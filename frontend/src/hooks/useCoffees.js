// src/hooks/useCoffees.js
import { useState, useEffect } from 'react'
import { coffeeAPI } from '../services/api'

export const useCoffees = () => {
  const [coffees, setCoffees] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  useEffect(() => {
    const fetchCoffees = async () => {
      try {
        setLoading(true)
        const data = await coffeeAPI.getAll()
        setCoffees(data)
        setError(null)
      } catch (err) {
        setError(err.message)
        setCoffees([])
      } finally {
        setLoading(false)
      }
    }

    fetchCoffees()
  }, [])

  return { coffees, loading, error }
}
