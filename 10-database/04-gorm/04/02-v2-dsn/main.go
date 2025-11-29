package main

import (
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/jinzhu/gorm"
)

func main() {

	// GORM V2 dsn BAĞLANTI FORMATI
	dsn := "user:mysql@password=1234567@tcp(127.0.0.1:3306)/mysql?charset=utf8mb4&parseTime=True&loc=Local"

	// GORM v2 ile veritabanına bağlanılır
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error())
	}

	db.Migrator().DropTable(&User{}) // * Tabloyu sil (varsa). v2’de tablo işlemleri "Migrator()" ile yapılır

	db.AutoMigrate(&User{}) // * Yeni tablo oluştur. AutoMigrate => tabloyu oluşturur veya eksik kolonları günceller

	// Kullanıcı listesini döngüyle veritabanına ekle
	// db.Create => INSERT işlemi
	for _, user := range users {
		db.Create(&user)
	}

	u := User{} // * İlk kaydı almak için boş struct oluştur

	db.First(&u) // * First => veritabanındaki ilk satırı çeker
	// db.Last(&u) => Tablonun son kaydını almak için kullanılabilir

	fmt.Println(u)

}

type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

var users []User = []User{
	User{Username: "mzuckerberg", FirstName: "Mark", LastName: "Zuckerberg"},
	User{Username: "bgates", FirstName: "Bill", LastName: "Gates"},
	User{Username: "sjobs", FirstName: "Steve", LastName: "Jobs"},
	User{Username: "lellison", FirstName: "Larry", LastName: "Ellison"},
}
