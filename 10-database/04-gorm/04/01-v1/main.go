package main

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

func main() {

	// DB BAĞLANTISI.
	db, err := gorm.Open("mysql", "user=mysql password=1234567 dbname=mysql sslmode=disable")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	db.DropTable(&User{}) // * TABLOYU SİL(VARSA)

	db.CreateTable(&User{}) // * YENİ TABLO OLUŞTUR.

	//? Kullanıcı listesini döngüyle veritabanına kaydet
	for _, user := range users {
		db.Create(&user)
	}

	u := User{} // * DB'den kayıt çekmek için yeni bir user OLUŞTUR..

	db.First(&u) // * İlk kaydı getirir..

	/*db.Last(&u) tablodaki son satırı çeker*/
	fmt.Println(u) // * sonuçları yazdırır.

}

// GORM v1 otomatik olarak ID alanını primary key kabul eder
type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

// Veritabanına eklenecek başlangıç kullanıcı listesi
var users []User = []User{
	User{Username: "mzuckerberg", FirstName: "Mark", LastName: "Zuckerberg"},
	User{Username: "bgates", FirstName: "Bill", LastName: "Gates"},
	User{Username: "sjobs", FirstName: "Steve", LastName: "Jobs"},
	User{Username: "lellison", FirstName: "Larry", LastName: "Ellison"},
}
