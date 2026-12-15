package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Teacher struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Position string `json:"position"`
	LabName  string `json:"labName"`
}

var teachers = []Teacher{
	{ID: 1, Name: "山田 太郎", Position: "教授", LabName: "山田研究室"},
	{ID: 2, Name: "佐藤 花子", Position: "准教授", LabName: "佐藤研究室"},
}

func findTeachers() ([]Teacher, error) {
	rows, err := db.Query("SELECT id, name, position, lab_name FROM teachers ORDER BY id") // ① 表の名前
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []Teacher{}
	for rows.Next() {
		var t Teacher
		if err := rows.Scan(&t.ID, &t.Name, &t.Position, &t.LabName); err != nil { // ② 研究室名
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func listTeachers(w http.ResponseWriter, r *http.Request) {
	list, err := findTeachers()
	if err != nil {
		http.Error(w, "データを取得できませんでした", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func getTeacher(w http.ResponseWriter, r *http.Request) {
	//URLのIDを数字に変える
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "IDは数字で指定してください", http.StatusBadRequest)
		return
	}
	//該当のIDを持つ先生を探して、JSONに
	for _, t := range teachers {
		if t.ID == id {
			w.Header().Set("Content-type", "application/json")
			json.NewEncoder(w).Encode(TeacherDetail{Teacher: t, Items: findItems(t.ID)})
			return
		}
	}
	http.Error(w, "先生が見つかりません", http.StatusNotFound)
}
