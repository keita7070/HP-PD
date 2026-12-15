package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type Teacher struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Position string `json:"position"`
	LabName  string `json:"labName"`
}

// DBが空のときに入れる仮データ
var teachers = []Teacher{
	{ID: 1, Name: "山田 太郎", Position: "教授", LabName: "山田研究室"},
	{ID: 2, Name: "佐藤 花子", Position: "准教授", LabName: "佐藤研究室"},
}

// DBから全員を読む
func findTeachers() ([]Teacher, error) {
	rows, err := db.Query("SELECT id, name, position, lab_name FROM teachers ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []Teacher{}
	for rows.Next() {
		var t Teacher
		if err := rows.Scan(&t.ID, &t.Name, &t.Position, &t.LabName); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

// DBから1人だけ読む
func findTeacher(id int) (Teacher, error) {
	var t Teacher
	err := db.QueryRow(
		"SELECT id, name, position, lab_name FROM teachers WHERE id = ?", id,
	).Scan(&t.ID, &t.Name, &t.Position, &t.LabName)
	return t, err
}

// GET /api/teachers
func listTeachers(w http.ResponseWriter, r *http.Request) {
	list, err := findTeachers()
	if err != nil {
		http.Error(w, "データを取得できませんでした", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

// GET /api/teachers/{id}
func getTeacher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "IDは数字で指定してください", http.StatusBadRequest)
		return
	}

	t, err := findTeacher(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "先生が見つかりません", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "データを取得できませんでした", http.StatusInternalServerError)
		return
	}

	list, err := findItems(t.ID)
	if err != nil {
		http.Error(w, "データを取得できませんでした", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(TeacherDetail{Teacher: t, Items: list})
}
