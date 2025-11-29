package main

import (
	"fmt"

	"github.com/jinzhu/gorm" // GORM v1
	_ "github.com/lib/pq"    // PostgreSQL driver (blank import)
)

// *WHERE FİLTRESİ
func main() {

	//* Veritabanına bağlanma (GORM v1)
	db, err := gorm.Open("mysql", "user=mysql password=1234567 dbname=mysql sslmode=disable")
	if err != nil {
		panic(err.Error()) // Bağlantı hatası varsa programı durdur
	}
	defer db.Close() // Program bitince bağlantıyı kapat

	// Var olan tabloyu sil
	db.DropTable(&User{})

	// Yeni tablo oluştur
	db.CreateTable(&User{})

	// Başlangıç kullanıcılarını veritabanına ekle
	for _, user := range users {
		db.Create(&user)
	}

	//* WHERE filtresi için örnek user nesnesi
	u := User{Username: "gcömert"}

	//* db.Where => Verilen struct veya kolonlara göre filtre uygular
	//* First => ilk eşleşen kaydı getirir
	db.Where(&u).First(&u)
	fmt.Println(u) // Bulunan kullanıcıyı yazdır

	//* Kayıt güncelleme
	u.LastName = "Cömert" // Soyadını güncelle

	//* db.Save => Primary key'e göre güncelleme yapar (UPDATE)
	db.Save(&u)

	// Güncellenmiş kullanıcıyı tekrar çekmek için boş struct
	user := User{}

	//* Tekrar WHERE filtresi ile güncel kaydı getir
	db.Where(&u).First(&user)
	fmt.Println(user)
}

type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

// Başlangıç kullanıcı listesi
var users []User = []User{
	User{Username: "mzuckerberg", FirstName: "Mark", LastName: "Zuckerberg"},
	User{Username: "bgates", FirstName: "Bill", LastName: "Gates"},
	User{Username: "sjobs", FirstName: "Steve", LastName: "Jobs"},
	User{Username: "lellison", FirstName: "Larry", LastName: "Ellison"},
	User{Username: "gcömert", FirstName: "Gökhan", LastName: "Mert"},
}
