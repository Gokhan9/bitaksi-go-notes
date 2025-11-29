package main

import (
	"gorm.io/driver/mysql" // MySQL driver
	"gorm.io/gorm"         // GORM v2 ana paket
)

// *WHERE FİLTRESİ, tablo oluşturma örneği
func main() {
	// DSN formatı (GORM v2)
	dsn := "user:mysql@password=1234567@tcp(127.0.0.1:3306)/mysql?charset=utf8mb4&parseTime=True&loc=Local"

	// Veritabanına bağlanma
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err.Error())
	}

	//* Category tablosunu sil ve oluştur
	db.Migrator().DropTable(&Category{})
	db.AutoMigrate(&Category{})

	//* User tablosunu sil ve oluştur
	db.Migrator().DropTable(&User{})
	db.AutoMigrate(&User{})
}

// Category modeli
type Category struct {
	gorm.Model // Otomatik olarak ID, CreatedAt, UpdatedAt, DeletedAt kolonlarını ekler
}

// User modeli
type User struct {

	// Primary key alanı
	ID int `gorm:"primaryKey"`

	// UserID varchar(15), boş olamaz
	UserID int `sql:"type:VARCHAR(15);not null"`

	// Username alanı 100 karakter limitli, boş olamaz, kolon adı FirstName
	Username string `sql:"size:100;not null" gorm:"column:FirstName"`

	// FName alanı
	FName string

	// LName alanı unique, boş olamaz, default değeri "Unknown", kolon adı LastName
	LName string `sql:"unique:unique_index;not null;DEFAULT:'Unknown'" gorm:"column:LastName"`

	// Count alanı AUTO_INCREMENT
	Count int `gorm:"autoIncrement"`

	// TempField alanı veritabanına kaydedilmez
	TempField bool `gorm:"-"`
}
