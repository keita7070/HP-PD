export type Teacher = {
    id:         number
    name:       string
    position:    string
    labName:    string
}

export type Item={
    id:         number
    teacherId:  number
    section:    'teacher' | 'lab'
    heading:    string
    body:       string
}

export type TeacherDetail = Teacher & {
    items: Item[]
}