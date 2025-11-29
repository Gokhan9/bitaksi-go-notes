package main

import (
	"fmt"
	"strconv"
)

/*

Struct Nedir?

Birden fazla veri ve türü organize etmeye yarar.
*Birçok OOP dilde ki "sınıfların" yerine "Go dilinde struct" nesnesi kullanılır.
*/

type Human struct {
	FirstName string
	LastName  string
	Age       int
}

func newHuman(firstname, lastName string) *Human {
	//Constructor
	h := new(Human)
	h.FirstName = firstname
	h.LastName = lastName
	return h
}

func main() {

	// nesne örneği oluşturma

	// v1: başlangıç değeriyle human nesne örneği oluşturma

	humX := Human{FirstName: "Gökhan"}
	fmt.Println(humX.FirstName)

	// v2
	humY := new(Human)
	fmt.Println(humY.Age)

	// Go'da constructor nasıl kullanılır?
	// GENEL KULLANIMDIR. BİL
	x := newHuman("CO", "H")
	fmt.Println(x)

	// human struct'ını kullanalı - hum1
	hum1 := Human{"Gökhan", "CÖMERT", 26}
	fmt.Println(hum1)
	fmt.Println(hum1.FirstName + " " + hum1.LastName + " / " + strconv.Itoa(26)) // Not: strconv.Itoa() ile "int to string" işlemi yapmadan int ile string türleri birleştirilemez.
	fmt.Println(hum1.FirstName)

	//hum2
	hum2 := Human{FirstName: "Gökhan", Age: 26}
	fmt.Println(hum2)

	//pointer ile
	pot := Human{FirstName: "Gökhan", LastName: "CÖMERT", Age: 26}
	fmt.Println(pot.FirstName)

	println("Pointer kullanılmayan pot nesnesi...")

	point1 := pot
	fmt.Println(point1)
	fmt.Println(pot)
	point1.Age = 26
	fmt.Println(point1)
	fmt.Println(pot)

	println("Pointer kullanılan pot nesnesi...")

	point2 := &pot
	fmt.Println(point2)
	fmt.Println(pot)

	point2.Age = 99
	fmt.Println(point2)
	fmt.Println(pot)
}
