package main

import (
	"gorm.io/driver/mysql" // MySQL driver
	"gorm.io/gorm"         // GORM v2 ana paket
)

// * GORM v2 ile struct üzerinden tablo adını değiştirme

func main() {

	// GORM v2 DSN formatı
	dsn := "user:mysql@password=1234567@tcp(127.0.0.1:3306)/mysql?charset=utf8mb4&parseTime=True&loc=Local"

	// Veritabanına bağlanma
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error())
	}

	//* Var olan tabloyu sil (TableName() ile belirlenen isimle)
	db.Migrator().DropTable(&User{})

	//* Tabloyu oluştur (TableName() ile belirlenen isimle)
	db.AutoMigrate(&User{})
}

// User modeli
type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

// TableName fonksiyonu
// * "GORM v2" de tablo adı bu fonksiyon ile override edilir..
func (User) TableName() string {
	return "OldUsers"
}
