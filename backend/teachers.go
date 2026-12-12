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

// wで返事を書き込む先を指定し、rが届いたリクエスト（URLなどの情報が入っている）
func listTeachers(w http.ResponseWriter, r *http.Request) {
	//データの種類を伝える、下のコード場合は、JSONであることを教える
	w.Header().Set("Content-Type", "application/json")
	//JSONに変えて送る
	json.NewEncoder(w).Encode(teachers)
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
