
package main

import (
	"log"

	"github.com/Krishno-7982/student-api/internal/config"
	"github.com/Krishno-7982/student-api/internal/storage"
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

	log.Println("Student API started successfully!")
}
