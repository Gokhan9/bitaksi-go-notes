package main

import "fmt"

func main() {

	var p *int    // p adında bir "int" pointer'ı (işaretçi) tanımlanıyor, ancak şu an hiçbir yeri göstermiyor (nil durumda)
	if p != nil { // Eğer p nil değilse (yani bir adres gösteriyorsa)
		fmt.Println("value of p:", *p) // p'nin gösterdiği adresin içindeki değeri ekrana yazdır
	} else { // Eğer p nil ise (yani hiçbir yeri göstermiyorsa)
		fmt.Println("p is nil") // "p is nil" mesajını ekrana yazdır
	}

	var v int = 42 // v adında bir integer değişken tanımlanıyor ve değeri 42 atanıyor
	p = &v         // p artık v değişkeninin adresini gösteriyor (yani p -> v) Hafızada ki adres, değer

	if p != nil { // p artık nil değil çünkü bir adresi gösteriyor
		fmt.Println("value of p:", *p) // *p ile p’nin gösterdiği adresteki değeri (yani v’nin değeri olan 42’yi) ekrana yazdır
	} else { // *p ile p’nin gösterdiği adresteki değeri (yani v’nin değeri olan 42’yi) ekrana yazdır
		fmt.Println("p is nil")
	}
}
