package main

import (
	"fmt"

	"gorm.io/driver/postgres" // PostgreSQL driver (GORM v2)
	"gorm.io/gorm"            // GORM v2 ana paket
)

func main() {

	// DSN formatı GORM v2
	dsn := "user=postgres password=1234567 dbname=productdbs sslmode=disable"

	// GORM v2 ile PostgreSQL bağlantısı
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error()) // Hata durumunda programı durdur
	}

	//* Alt seviye sql.DB nesnesine erişmek
	sqlDB, err := db.DB()
	if err != nil {
		panic(err.Error())
	}
	defer sqlDB.Close() //* Program bitince bağlantıyı kapat

	// DB bağlantısını test etmek
	err = sqlDB.Ping()
	if err != nil {
		panic(err.Error())
	}

	fmt.Println("Connection to database established (GORM v2).")
}
