package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Model sesuai tabel sensors
type Sensor struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	Tds         float64 `json:"tds"`
	Temperature float64 `json:"temperature"`
	Batch       int     `json:"batch"`
	Minute      int     `json:"minute"`
}

func main() {
	// Load env
	_ = godotenv.Load(".env.local")

	dsn := fmt.Sprintf(
		"%s:%s@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// db.AutoMigrate(&Sensor{})

	// Routing
	http.HandleFunc("/sensors/", func(w http.ResponseWriter, r *http.Request) {
		// Hanya izinkan GET
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Ambil batch dari URL: /sensors/{batch}
		batch := strings.TrimPrefix(r.URL.Path, "/sensors/")
		if batch == "" {
			http.Error(w, "Batch is required", http.StatusBadRequest)
			return
		}

		var sensors []Sensor
		if err := db.Where("batch = ?", batch).Find(&sensors).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Response JSON
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]any{
			"data": sensors,
		})
	})

	http.HandleFunc("/sensors", func(w http.ResponseWriter, r *http.Request) {
		// Hanya POST
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Pastikan JSON
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Content-Type must be application/json", http.StatusBadRequest)
			return
		}

		var sensor Sensor

		// Decode JSON body
		if err := json.NewDecoder(r.Body).Decode(&sensor); err != nil {
			http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}

		// Insert ke database
		if err := db.Create(&sensor).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Response sukses
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"message": "sensor data inserted",
		})
	})

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
