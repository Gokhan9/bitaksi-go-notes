package main

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

// *WHERE FİLTRESI
func main() {

	// GORM V1
	db, err := gorm.Open("mysql", "user=mysql password=1234567 dbname=mysql sslmode=disable")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	db.DropTable(&User{})   // Var olan user tablosunu sil
	db.CreateTable(&User{}) // Yeni user tablosu oluştur.

	// Kullanıcı listesini veritabanına kaydet
	for _, user := range users {
		db.Create(&user)
	}

	//* WHERE filtresi ile kayıt silme işlemi
	db.Where(&User{Username: "gcömert"}).Delete(&User{})

	fmt.Println("done")

}

type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

// Veritabanına eklenecek başlangıç kullanıcıları
var users []User = []User{
	User{Username: "mzuckerberg", FirstName: "Mark", LastName: "Zuckerberg"},
	User{Username: "bgates", FirstName: "Bill", LastName: "Gates"},
	User{Username: "sjobs", FirstName: "Steve", LastName: "Jobs"},
	User{Username: "lellison", FirstName: "Larry", LastName: "Ellison"},
	User{Username: "gcömert", FirstName: "Gökhan", LastName: "Cömert"},
}
