package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	if err := openDB(); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/teachers", listTeachers)
	mux.HandleFunc("GET /api/teachers/{id}", getTeacher)

	log.Println("http://localhost:8080 で起動")
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
