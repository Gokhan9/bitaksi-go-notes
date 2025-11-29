package main

import (
	"fmt"

	"gorm.io/driver/mysql" // MySQL driver (GORM v2)
	"gorm.io/gorm"         // GORM v2 ana paket
)

// *WHERE FİLTRESİ ile DELETE işlemi (GORM v2)
func main() {

	//* GORM V2 bağlanma için DSN formatı
	dsn := "user:mysql@password=1234567@tcp(127.0.0.1:3306)/mysql?charset=utf8mb4&parseTime=True&loc=Local"

	// Veritabanına bağlanma
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error()) // Hata olursa programı durdur
	}

	// Var olan User tablosunu sil
	db.Migrator().DropTable(&User{})

	// Yeni User tablosu oluştur
	db.AutoMigrate(&User{})

	// Kullanıcıları DB'ye kaydet
	for _, user := range users {
		db.Create(&user)
	}

	//* GORM v2'de WHERE kullanarak DELETE işlemi
	// Koşula uyan kayıt(lar)ı siler
	db.Where(&User{Username: "gcömert"}).Delete(&User{})

	fmt.Println("done")
}

// User modeli
type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

// Kayıt olarak eklenecek kullanıcı listesi
var users []User = []User{
	User{Username: "mzuckerberg", FirstName: "Mark", LastName: "Zuckerberg"},
	User{Username: "bgates", FirstName: "Bill", LastName: "Gates"},
	User{Username: "sjobs", FirstName: "Steve", LastName: "Jobs"},
	User{Username: "lellison", FirstName: "Larry", LastName: "Ellison"},
	User{Username: "gcömert", FirstName: "Gökhan", LastName: "Cömert"},
}
