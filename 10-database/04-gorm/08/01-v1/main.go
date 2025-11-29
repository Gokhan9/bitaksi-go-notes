package main

import (
	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

// *WHERE FİLTRESI
func main() {
	// GORM v1 ile veritabanına bağlanma
	db, err := gorm.Open("mysql", "user=mysql password=1234567 dbname=mysql sslmode=disable")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	//* Category tablosunu sil ve oluştur
	db.DropTable(&Category{})
	db.CreateTable(&Category{})

	//* User tablosunu sil ve oluştur
	db.DropTable(&User{})
	db.CreateTable(&User{})

}

// Category modeli
type Category struct {
	gorm.Model //* Otomatik olarak id, createdAt, updatedAt, deletedAt kolonlarını ekler
}

type User struct {

	//* "GORM" doesn't like 'id'. Should be "ID".
	// GORM v1 id alanını otomatik olarak primary key kabul etmez.
	// Bu yüzden ID büyük harfle yazılmalı ve primary_key etiketi eklenmeli.
	ID int `gorm:"primary_key"`

	//* Creates a primary key for "UserID".
	// UserID alanı varchar(15), boş olamaz
	UserID int `sql:"type:VARCHAR(15);not null"`

	//* Creates constraints for "Username"
	//* -> "15" character max limit and not be passed a the blank
	// Username alanı 100 karakter limitli, boş olamaz
	// GORM kolon adını FirstName olarak belirleyecek
	Username string `sql:"size:100;not null" gorm:"column:FirstName"`

	//* Creates constraints for "FirstName"
	//* -> "100" character max limit, Not be passed a the blank, Column name will not be "FName", will be "FirstName"
	// FName alanı 100 karakter limitli (sql tag ile sınırlandırılabilir)
	FName string

	//* Creates constraints for "LastName"
	//* -> Unique index/constraint, Not be passed a the blank, Default value is '"Unknown"',
	//* Column name will not be "LName", will be "LastName"
	// LName alanı unique, boş olamaz, default değeri "Unknown"
	// Kolon adı LastName olacak
	LName string `sql:"unique:unique_index;not null;DEFAULT:'Unknown'" gorm:"column:LastName"`

	// Count alanı AUTO_INCREMENT (otomatik artan sayı)
	Count int `gorm"AUTO_INCREMENT"`

	// TempField alanı veritabanına kaydedilmez
	TempField bool `sql:"-"`
}
