package main

import (
	"fmt"  //* Ekrana yazmak/basmak
	"time" //* Doğum tarihi gibi zaman nesneleri için..
)

// * Person → Bir kişinin temel bilgilerini tutan struct.
type Person struct {
	FirstName, LastName string    //* AD ve SOYAD
	Dob                 time.Time //* Doğum tarihi (time.Time tipinde)
	Email, Location     string    //* Email ve yaşadığı yer
}

// * PrintName → Kişinin ad ve soyadını yazdıran metod
// ! "p" => " value receiver(p)" yani ALICI.
func (p Person) PrintName() {
	fmt.Printf("%s %s\n", p.FirstName, p.LastName)
}

// * PrintDetails → Kişinin detaylı bilgilerini ekrana yazdırır.
func (p Person) PrintDetails() {
	fmt.Printf("[Date of Birth: %s, Email: %s, Location: %s]", p.Dob.String(), p.Email, p.Location)
}

func main() {

	//* Person nesnesi oluşturulur
	//* Email, optional olduğu için verilmemiş.
	p := Person{
		FirstName: "Gökhan",
		LastName:  "CÖMERT",
		Dob:       time.Date(1999, time.May, 13, 0, 0, 0, 0, time.UTC),
		Email:     "gcancomert@gmail.com",
		Location:  "Istanbul",
	}
	p.PrintName()
	p.PrintDetails()
}
