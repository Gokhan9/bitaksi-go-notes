package main

import (
	"fmt"  //* Ekrana çıktı almak için
	"time" //* Doğum tarihi için gerekli time paketi
)

// * Person -> Bir kişinin temel bilgilerini tutan yapı.
type Person struct {
	FirstName, LastName string    //* İsim ve soyisim
	Dob                 time.Time //* Doğum tarihi
	Email, Location     string    //* E-posta ve bulunduğu şehir
}

// * PrintName -> Kişinin ad ve soyadını yazdırır.
// * "Pointer Receiver(*)" kullanılmış ama sadece okuma yapıyor.
func (p *Person) PrintName() {
	fmt.Printf("%s %s\n", p.FirstName, p.LastName)
}

// * PrintDetails -> Kişinin tüm detaylarını ekrana basar.
func (p *Person) PrintDetails() {
	fmt.Printf("[Date of Birth: %s, Email: %s, Location: %s]\n", p.Dob.String(), p.Email, p.Location)
}

// * ChangeLocations -> Kişinin Location bilgisini değiştirir.
// * "Pointer Receiver", struct üzerindeki alanı gerçekten değiştirmeyi sağlar.
func (p *Person) ChangeLocations(nL string) {
	p.Location = nL
}

func main() {

	//* Person nesnesi oluşturuluyor.
	p := Person{
		FirstName: "Gökhan",
		LastName:  "CÖMERT",
		Dob:       time.Date(1999, time.May, 13, 0, 0, 0, 0, time.UTC),
		Email:     "gcancomert1@gmail.com",
		Location:  "Istanbul",
	}

	p.PrintName()               //* Ad-Soyad yazdırılır.
	p.PrintDetails()            //* Detaylar yazdırılır
	p.ChangeLocations("Ankara") //* Konum Değiştirme - eksik olan parametre eklendi.
	p.PrintDetails()            //* Değişiklik sonrası tekrar yazdırdık.
}
