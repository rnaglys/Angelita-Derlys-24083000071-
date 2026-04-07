import { useEffect, useState } from 'react'
import { fetchUsers, fetchProducts, User, Product } from './services/api'
import './index.css'

function App() {
  const [users, setUsers] = useState<User[]>([])
  const [products, setProducts] = useState<Product[]>([])

  useEffect(() => {
    fetchUsers()
      .then(setUsers)
      .catch(console.error)
    
    fetchProducts()
      .then(setProducts)
      .catch(console.error)
  }, [])

  return (
    <div className="container">
      <h1>Fullstack Dashboard</h1>
      <div className="grid">
        <div className="card">
          <h2>Users</h2>
          <ul>
            {users.map(u => (
              <li key={u.id}>{u.name} ({u.email})</li>
            ))}
            {users.length === 0 && <li>No users found.</li>}
          </ul>
        </div>
        <div className="card">
          <h2>Products</h2>
          <ul>
            {products.map(p => (
              <li key={p.id}>{p.name} - ${p.price}</li>
            ))}
            {products.length === 0 && <li>No products found.</li>}
          </ul>
        </div>
      </div>
    </div>
  )
}

export default App
