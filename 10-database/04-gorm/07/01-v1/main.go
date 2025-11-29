package main

import (
	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
)

// go get -u github.com/jinzhu/gorm
// go get -u github.com/lib/pq

func main() {

	db, err := gorm.Open("mysql", "user=mysql password=1234567 dbname=mysql sslmode=disable")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	db.DropTable(&User{})
	db.CreateTable(&User{})

}

type User struct {
	ID        uint
	Username  string
	FirstName string
	LastName  string
}

// * change the name of the table created automatically with the struct
// * Bu fonksiyonla birlikte DB'de oluşturulacak tablonun adı haline gelir.
// ? "GORM v1", bu fonksiyon varsa tabloyu struct adı yerine bu isimle oluşturur
func (u User) TableName() string {
	return "OldUsers"
}
