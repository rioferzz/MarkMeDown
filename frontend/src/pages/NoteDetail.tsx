import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import ReactMarkdown from 'react-markdown'
import api from '../api/api'
import Layout from '../components/Layout'

const NoteDetail = () => {
  const { id } = useParams()
  const [note, setNote] = useState<any>(null)

  useEffect(() => {
    api.get(`/notes/`+id).then(res => setNote(res.data.data))
  }, [id])

  if (!note) return <Layout><p>Loading...</p></Layout>

  return (
    <Layout>
      <article className="prose max-w-none bg-white p-6 rounded shadow">
        <div className="flex justify-between items-center mb-4">
          <h1>{note.title} {note.is_favorite && '⭐'}</h1>
          <div className="space-x-2">
            <Link to={`/note/`+note.id+`/edit`} className="text-blue-600">Edit</Link>
          </div>
        </div>
        <ReactMarkdown>{note.content}</ReactMarkdown>
      </article>
    </Layout>
  )
}

export default NoteDetail