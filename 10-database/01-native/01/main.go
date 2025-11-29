package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// * go mod init "projectname" - go get github.com/go-sql-driver/mysql - go mod tidy
// * go get github.com/lib/pq
func main() {

	//* POSTGRES için
	connString := fmt.Sprintf("postgres://postgres:1234567@localhost:5432/bitaksi-go?sslmode=disable")
	_, err := sql.Open("postgres", connString)
	if err != nil {
		panic(err.Error())
	}

	fmt.Println("PostgreSQL bağlantısı başarılı!")

	//* MYSQL için
	db, err := sql.Open("mysql", "root:123456@/productdb") //* "user:password@/dbname"
	if err != nil {
		panic(err)
	}

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	fmt.Println("MySQL Bağlantısı başarılı!")
}
