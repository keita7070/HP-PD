import{ useEffect, useState} from 'react'
import { Link, useParams } from 'react-router'
import type { TeacherDetail } from './types'

function TeacherPage(){
    const {id}=useParams()
    const [teacher, setTeacher]=useState<TeacherDetail | null>(null)
    const [error, setError]=useState('')

    useEffect(()=>{
        fetch(`/api/teachers/${id}`)
        .then((res)=>{
            if(!res.ok) throw new Error('取得に失敗しました')
                return res.json()
        })
        .then((data)=> setTeacher(data))
        .catch(()=> setError('先生の情報を読み込めませんでした'))
    }, [id])

    if (error) return <p>{error}</p>
    if(!teacher) return <p>読み込み中...</p>

    const teacherItems=teacher. items.filter((item)=>item.section ==='teacher')
    const labItems=teacher.items.filter((item)=> item.section ==='lab')

    return (
        <main>
            <Link to="/">ホームに戻る</Link>

            <section>
                <h1>{teacher.name}</h1>
                <p>{teacher.position}</p>
                {teacherItems.map((item)=>(
                    <div key={item.id}>
                        <h3>{item.heading}</h3>
                        <p>{item.body}</p>
                    </div>
                ))}
            </section>

            <section>
                <h2>{teacher.labName}</h2>
                {labItems.map((item)=>(
                    <div key={item.id}>
                        <h3>{item.heading}</h3>
                        <p>{item.body}</p>
                    </div>
                ))}
            </section>
        </main>
    )
}

export default TeacherPage