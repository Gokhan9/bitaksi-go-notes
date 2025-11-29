package main

import (
	"gorm.io/driver/postgres" // PostgreSQL driver (GORM V2)
	"gorm.io/gorm"            // GORM V2 ana paket
)

func main() {

	// PostgreSQL bağlantı stringi
	dsn := "host=localhost user=postgres password=1234567 dbname=postgress sslmode=disable"

	// GORM V2 ile veritabanına bağlanma
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	// Tabloyu otomatik oluşturur (CreateTable yerine)
	db.AutoMigrate(&User{})

	println("Connection to database established (GORM V2)")

}

// Bu struct DB tablosunu temsil eder
type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}
