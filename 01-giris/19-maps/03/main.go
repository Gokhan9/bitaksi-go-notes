package main

import "fmt"

func main() {

	// chapts adında int -> string map tanımlıyoruz
	var chapts map[int]string

	// make() ile map için bellek tahsis edilir.
	chapts = make(map[int]string)

	// Map'e eleman ekleme
	chapts[1] = "Beginning go"
	chapts[2] = "go fundamentals"
	chapts[3] = "struct and interfaces"

	// chapts map'inin üzerinde range ile dolaşma
	for k, v := range chapts {
		fmt.Printf("Key: %d Value: %s\n", k, v)
	}

	// Kısa yoldan map oluşturma (literal syntax)
	langs := map[string]string{
		"EL" : "Greek",
		"EN" : "English",
		"ES" : "Spanish",
		"FR" : "French",
		"HI" : "Hindi",
	}

	// Bir elemanı key ile silme
	delete(langs, "EL")

	// Bir anahtarın var olup olmadığını kontrol etme
	// langs["EL"] artık yok → ok = false
	if lan, ok := langs["EL"]; ok {
		fmt.Println(lan)
	} else {
		fmt.Println("\nKey doesnt exists")
	}
	
	// langs["EN"] var → ok = true
	if lan, ok := langs["EN"]; ok {
		fmt.Println(lan)
	} else {
		fmt.Println("doesnt exists.")
	}

	// Map fonksiyona gönderildiğinde KOPYALANMAZ → referans geçer
	removeLan(langs, "HI")
	
	// Fonksiyon "HI" (Hindi) değerini sildiği için artık map'te yoktur.
	for k, v := langs{
		fmt.Printf("Key: %s Value: %s\n", k, v)
	}
}

// Map’i parametre olarak alan fonksiyon
// delete() çağrısı orijinal map'te değişiklik yapar
func removeLan(langs map[string]string, key string) {
	delete(langs, key)
}