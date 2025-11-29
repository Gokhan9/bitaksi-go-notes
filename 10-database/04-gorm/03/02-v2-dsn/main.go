package main

import (
	"fmt"

	"gorm.io/driver/mysql" // MySQL için GORM v2 driver
	"gorm.io/gorm"         // GORM v2 ana paket
)

func main() {

	// GORM v2'de DSN formatı farklıdır.
	// Kullanıcı adı, şifre, host, port, veritabanı, charset gibi bilgiler içerir.
	dsn := "user:mysql@password=1234567@tcp(127.0.0.1:3306)/mysql?charset=utf8mb4&parseTime=True&loc=Local"

	// GORM v2 ile veritabanına bağlanma
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error()) // Bağlantı hata verirse uygulamayı durdur
	}

	// #1: Eski tabloyu sil (varsa)
	// v2’de tablo işlemleri Migrator üzerinden yapılır.
	db.Migrator().DropTable(&User{})

	// #2: Yeni tablo oluştur
	// AutoMigrate => tabloyu oluşturur veya eksik kolonları tamamlar
	db.AutoMigrate(&User{})

	// #3: Örnek kullanıcı oluşturma
	// Struct değerleri atanır
	user := User{
		Username:  "gökhancömert",
		FirstName: "Gökhan",
		LastName:  "CÖMERT",
	}

	// Veri ekleme
	// Create => struct'ı veritabanına INSERT eder
	db.Create(&user)

	// Kaydedilen user objesini ekrana yazdırır
	fmt.Println(user)

	println("done") // Program bitti mesajı
}

// Kullanıcı tablosu için model.
// GORM v2 de ID alanını otomatik olarak Primary Key kabul eder.
type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}
