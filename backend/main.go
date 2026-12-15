package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	if err := openDB(); err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 3 && os.Args[1] == "create-admin" {
		if err := createAdmin(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		log.Println("管理者を作成しました")
		return
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/teachers", listTeachers)
	mux.HandleFunc("GET /api/teachers/{id}", getTeacher)
	mux.HandleFunc("POST /api/login", login)
	mux.HandleFunc("POST /api/logout", logout)
	mux.HandleFunc("GET /api/me", me)

	log.Println("http://localhost:8080 で起動")
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
