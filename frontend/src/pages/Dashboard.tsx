import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import api from '../api/api'
import Layout from '../components/Layout'

interface Note {
  id: number
  title: string
  status: string
  is_favorite: boolean
  updated_at: string
}

const Dashboard = () => {
  const [notes, setNotes] = useState<Note[]>([])
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)

  const fetchNotes = async () => {
    try {
      const res = await api.get('/notes', { params: { page, limit: 10, search, status } })
      setNotes(res.data.data)
      setTotal(res.data.pagination.total)
    } catch (err) {
      console.error(err)
    }
  }

  useEffect(() => { fetchNotes() }, [page, search, status])

  const handleDelete = async (id: number) => {
    if (confirm('Delete this note?')) {
      await api.delete(`/notes/` + id)
      fetchNotes()
    }
  }

  return (
    <Layout>
      <div className="flex gap-4 mb-4">
        <input placeholder="Search..." value={search} onChange={e => setSearch(e.target.value)}
          className="flex-1 p-2 border rounded" />
        <select value={status} onChange={e => setStatus(e.target.value)} className="p-2 border rounded">
          <option value="">All</option>
          <option value="active">Active</option>
          <option value="archived">Archived</option>
        </select>
      </div>
      <div className="grid gap-4">
        {notes.map(note => (
          <div key={note.id} className="bg-white p-4 rounded shadow flex justify-between items-center">
            <div>
              <Link to={`/note/`+note.id} className="text-lg font-semibold text-blue-700 hover:underline">
                {note.title} {note.is_favorite && '⭐'}
              </Link>
              <p className="text-sm text-gray-500">Status: {note.status}</p>
            </div>
            <div className="space-x-2">
              <Link to={`/note/`+note.id+`/edit`} className="text-blue-600">Edit</Link>
              <button onClick={() => handleDelete(note.id)} className="text-red-600">Delete</button>
            </div>
          </div>
        ))}
      </div>
      {total > 10 && (
        <div className="mt-4 flex justify-center gap-2">
          <button onClick={() => setPage(p => Math.max(1, p-1))} disabled={page===1}
            className="px-3 py-1 border rounded">Prev</button>
          <span className="self-center">{page}</span>
          <button onClick={() => setPage(p => p+1)} disabled={page*10 >= total}
            className="px-3 py-1 border rounded">Next</button>
        </div>
      )}
    </Layout>
  )
}

export default Dashboard