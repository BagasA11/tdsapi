package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Model sesuai tabel sensors
type Sensor struct {
	ID uint `json:"id" gorm:"primaryKey"`
	// SensorID  string  `json:"sensor_id"`
	tds         float64 `json:"tds"`
	temperature float64 `json:"temperature"`
	Batch       int     `json:"batch"`
	Timestamp   string  `json:"timestamp"`
	Minute      string  `json:"minute"`
}

func main() {
	// Koneksi ke MySQL
	godotenv.Load()
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"))

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate
	// db.AutoMigrate(&Sensor{})

	// Setup Gin
	r := gin.Default()

	// Endpoint GET data berdasarkan batch
	r.GET("/sensors/:batch", func(c *gin.Context) {
		batch := c.Param("batch")
		var sensors []Sensor

		if err := db.Where("batch = ?", batch).Find(&sensors).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": sensors})
	})

	// Jalankan server
	r.Run(":8080")
}
