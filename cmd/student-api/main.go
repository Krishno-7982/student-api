package main

import (
	"log"
	"net/http"

	"github.com/Krishno-7982/student-api/internal/config"
	"github.com/Krishno-7982/student-api/internal/storage"
	"github.com/Krishno-7982/student-api/internal/student"
)

func main() {

	cfg, err := config.LoadConfig("config/local.yaml")
	if err != nil {
		log.Fatal("Configuration loading failed:", err)
	}

	db, err := storage.ConnectMySQL(cfg)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	studentHandler := student.NewHandler(db)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /students", studentHandler.CreateStudent)
	mux.HandleFunc("GET /students", studentHandler.GetStudents)
	mux.HandleFunc("GET /students/{id}", studentHandler.GetStudentsWithId)
	addr := ":8080"

	log.Println("Student API started successfully!")

	err = http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal("Server failed:", err)
	}
}
