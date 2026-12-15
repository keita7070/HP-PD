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

// DBが空のときに入れる仮データ
var items = []Item{
	{ID: 1, TeacherID: 1, Section: "teacher", Heading: "経歴", Body: "〇〇大学を卒業"},
	{ID: 2, TeacherID: 1, Section: "lab", Heading: "研究テーマ", Body: "画像認識の研究"},
	{ID: 3, TeacherID: 2, Section: "teacher", Heading: "担当科目", Body: "プログラミング入門"},
}

// DBから、その先生の項目だけを読む
func findItems(teacherID int) ([]Item, error) {
	rows, err := db.Query(
		"SELECT id, teacher_id, section, heading, body FROM items WHERE teacher_id = ? ORDER BY id",
		teacherID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []Item{}
	for rows.Next() {
		var i Item
		if err := rows.Scan(&i.ID, &i.TeacherID, &i.Section, &i.Heading, &i.Body); err != nil {
			return nil, err
		}
		result = append(result, i)
	}
	return result, rows.Err()
}
