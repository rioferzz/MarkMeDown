import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

interface LayoutProps {
  children: React.ReactNode
}

const Layout = ({ children }: LayoutProps) => {
  const { logout } = useAuth()
  return (
    <div className="flex h-screen bg-gray-50">
      <aside className="w-64 bg-white shadow-md p-4 flex flex-col">
        <h1 className="text-xl font-bold mb-6">MarkMeDown</h1>
        <nav className="flex-1 space-y-2">
          <Link to="/" className="block p-2 rounded hover:bg-gray-100">Notes</Link>
          <Link to="/note/new" className="block p-2 rounded hover:bg-gray-100">New Note</Link>
        </nav>
        <button onClick={logout} className="p-2 bg-red-100 text-red-700 rounded hover:bg-red-200">
          Logout
        </button>
      </aside>
      <main className="flex-1 p-6 overflow-auto">
        {children}
      </main>
    </div>
  )
}

export default Layout