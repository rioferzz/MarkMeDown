import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import MDEditor from '@uiw/react-md-editor'
import api from '../api/api'
import Layout from '../components/Layout'

const NoteEditor = () => {
  const { id } = useParams()
  const navigate = useNavigate()
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [status, setStatus] = useState('active')
  const [categoryId, setCategoryId] = useState<number | null>(null)
  const [tagIds, setTagIds] = useState<number[]>([])
  const [categories, setCategories] = useState<any[]>([])
  const [tags, setTags] = useState<any[]>([])
  const isEdit = Boolean(id)

  useEffect(() => {
    const fetchMeta = async () => {
      const [catRes, tagRes] = await Promise.all([api.get('/categories'), api.get('/tags')])
      setCategories(catRes.data.data)
      setTags(tagRes.data.data)
    }
    fetchMeta()
    if (isEdit) {
      api.get(`/notes/`+id).then(res => {
        const n = res.data.data
        setTitle(n.title)
        setContent(n.content)
        setStatus(n.status)
        setCategoryId(n.category_id)
        setTagIds(n.tags.map((t:any)=>t.id))
      })
    }
  }, [id])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const payload = { title, content, status, category_id: categoryId, tag_ids: tagIds }
    try {
      if (isEdit) {
        await api.put(`/notes/`+id, payload)
      } else {
        await api.post('/notes', payload)
      }
      navigate('/')
    } catch (err: any) {
      alert(err.response?.data?.message || 'Error saving note')
    }
  }

  const toggleTag = (tagId: number) => {
    setTagIds(prev => prev.includes(tagId) ? prev.filter(t => t !== tagId) : [...prev, tagId])
  }

  return (
    <Layout>
      <form onSubmit={handleSubmit} className="space-y-4 max-w-4xl">
        <input type="text" value={title} onChange={e => setTitle(e.target.value)}
          placeholder="Title" className="w-full p-2 text-xl border rounded" required />
        <MDEditor value={content} onChange={(val) => setContent(val || '')} height={400} />
        <div className="flex gap-4 items-center">
          <select value={status} onChange={e => setStatus(e.target.value)} className="p-2 border rounded">
            <option value="active">Active</option>
            <option value="archived">Archived</option>
          </select>
          <select value={categoryId ?? ''} onChange={e => setCategoryId(e.target.value ? Number(e.target.value) : null)}
            className="p-2 border rounded">
            <option value="">No category</option>
            {categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>
        <div>
          <p className="font-medium mb-1">Tags:</p>
          <div className="flex flex-wrap gap-2">
            {tags.map(tag => (
              <label key={tag.id} className="flex items-center gap-1">
                <input type="checkbox" checked={tagIds.includes(tag.id)} onChange={() => toggleTag(tag.id)} />
                {tag.name}
              </label>
            ))}
          </div>
        </div>
        <button type="submit" className="px-6 py-2 bg-blue-600 text-white rounded hover:bg-blue-700">
          {isEdit ? 'Update' : 'Create'} Note
        </button>
      </form>
    </Layout>
  )
}

export default NoteEditor