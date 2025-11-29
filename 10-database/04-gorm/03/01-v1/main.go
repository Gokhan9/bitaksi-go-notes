package main

import (
	"fmt"

	"github.com/jinzhu/gorm" // GORM V1
	_ "github.com/lib/pq"
)

func main() {

	// * DB Bağlantısı - İlk Parametre: "Driver Adı", İkincisi "connection string". -GORM V1 İÇİN
	db, err := gorm.Open("mysql", "user=mysql password=1234567 dbname=mysql sslmode=disable")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	db.DropTable(&User{})   //* #1- ESKİ TABLOYU SİL(VARSA). DropTable => Varsa düşürür.
	db.CreateTable(&User{}) //* #2- STRUCT'A GÖRE YENİ TABLO OLUŞTUR.

	//* #3- ÖRNEK KULLANICI OLUŞTURMA.
	user := User{
		Username:  "gökhancömert",
		FirstName: "Gökhan",
		LastName:  "CÖMERT",
	}

	db.Create(&user) // * STRUCT'U DB'ye KAYDEDER.
	fmt.Println(user)

	println("done")
}

// Veritabanı tablosu için model struct'ı
// GORM v1 otomatik olarak ID alanını primary key kabul eder
type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}
