import { useEffect, useState } from 'react'
import type { Teacher } from './types'
import {Link} from 'react-router'

function HomePage() {
  const [teachers, setTeachers] = useState<Teacher[]>([])
  const [error, setError] = useState('')

  useEffect(() => {
    fetch('/api/teachers') // ① 先生一覧のAPI
      .then((res) => {
        if (!res.ok) throw new Error('取得に失敗しました')
        return res.json()
      })
      .then((data) => setTeachers(data))
      .catch(() => setError('先生の一覧を読み込めませんでした'))
  }, [])

  return (
    <main>
      <h1>先生・研究室紹介</h1>
      {error && <p>{error}</p>}
      <ul>
        {teachers.map((teacher) => (
          <li key={teacher.id}>
             <h2>
              <Link to={`/teachers/${teacher.id}`}>{teacher.name}</Link>
             </h2>
            <p>{teacher.position}</p>
            <p>{teacher.labName}</p>
          </li>
        ))}
      </ul>
    </main>
  )
}

export default HomePage