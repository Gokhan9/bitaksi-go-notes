package main

import (
	"fmt"

	"gorm.io/driver/mysql" // GORM v2 MySQL driver
	"gorm.io/gorm"         // GORM v2 ana paket
)

// *WHERE FİLTRESİ
func main() {

	//* GORM v2 DSN formatı
	dsn := "user:mysql@password=1234567@tcp(127.0.0.1:3306)/mysql?charset=utf8mb4&parseTime=True&loc=Local"

	//* Veritabanına bağlanma (GORM v2)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error()) // Hata durumunda programı durdur
	}

	// Var olan tabloyu sil
	db.Migrator().DropTable(&User{})

	// Yeni tablo oluştur
	db.AutoMigrate(&User{})

	// Kullanıcıları veritabanına ekle
	for _, user := range users {
		db.Create(&user)
	}

	//* WHERE filtresi için struct
	u := User{Username: "gcömert"}

	//* db.Where => filtre uygular
	//* First => ilk eşleşen kaydı çeker
	db.Where(&u).First(&u)
	fmt.Println(u)

	//* Kayıt güncelleme
	u.LastName = "Cömert" // Yeni soyad

	//* db.Save => Primary key'e göre UPDATE işlemi yapar
	db.Save(&u)

	// Güncel kullanıcıyı tekrar okumak için yeni bir struct
	user := User{}

	//* Tekrar WHERE koşuluyla güncel kaydı bul
	db.Where(&u).First(&user)
	fmt.Println(user)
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
	User{Username: "gcömert", FirstName: "Gökhan", LastName: "Mert"},
}
