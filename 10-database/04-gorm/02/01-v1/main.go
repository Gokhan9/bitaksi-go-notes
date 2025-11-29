package main

import (
	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

func main() {

	// Doğru PostgreSQL DSN formatı
	dsn := "host=localhost user=postgres password=1234567 dbname=postgress sslmode=disable"

	db, err := gorm.Open("postgres", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	db.CreateTable(&User{})

	println("Connection to database established")
}

type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}
