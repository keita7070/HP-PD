package main

type Item struct {
	ID        int    `json:"id"`
	TeacherID int    `json:"teacherId"`
	Section   string `json:"section"`
	Heading   string `json:"heading"`
	Body      string `json:"body"`
}

type TeacherDetail struct {
	Teacher
	Items []Item `json:"items"`
}

var items = []Item{
	{ID: 1, TeacherID: 1, Section: "teacher", Heading: "経歴", Body: "〇〇大学を卒業"},
	{ID: 2, TeacherID: 1, Section: "lab", Heading: "研究テーマ", Body: "画像認識の研究"},
	{ID: 3, TeacherID: 2, Section: "teacher", Heading: "担当科目", Body: "プログラミング入門"},
}

func findItems(teacherID int) []Item {
	result := []Item{}
	for _, item := range items {
		if item.TeacherID == teacherID {
			result = append(result, item)
		}
	}
	return result
}
