package main

// ? "GORM" altında "POSTGRESQL" Library'si kullanır.
import (
	"gorm.io/gorm" // * GORM: Go için popüler bir ORM kütüphanesi. (GORM V2)
)

// jinzhu/gorm → v1
// gorm.io/gorm → v2

// go get -u github.com/jinzhu/gorm.io/gorm
// go get -u github.com/lib/pq

// go get -u gorm.io/gorm
// go get -u gorm.io/driver/postgres

func main() {

	// * GORM V1 (gorm.Open(driverName, dsn))
	db, err := gorm.Open("postgres", "user=postgres password=1234567 dbname=productdbs sslmode=disable")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	dbase := db.DB()

	//* DB'nin gerçekten ulaşılabilir olduğunu test eder.
	err = dbase.Ping()
	if err != nil {
		panic(err.Error())
	}

	println("Connection to database established.")
}
