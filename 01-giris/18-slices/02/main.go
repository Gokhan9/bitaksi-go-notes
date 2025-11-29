package main

import "fmt"

func main() {

	// URL değere sahip bir string oluşturduk.
	rUri := "http://translate.google.com/#view=home&op=translate&sl=en&tl&text=demo"

	// string'in karakter uzunluğunu verir. YANİ URL TOPLAM KAÇ KARAKTERDEN OLUŞUYOR?
	fmt.Println(len(rUri))

	// urlText, rUri string'inin son 4 karakterini alır.
	urlText := rUri[len(rUri)-4 : len(rUri)]

	// Son 4 karakteri ekrana yazdırıyoruz. demo
	fmt.Println(urlText)
	// urlText := uUri[120: 4]
}

/* func example() {

	uUri = "http://translate.google.com/#view=home&op=translate&sl=en&tl&text=demo"

	fmt.Println(len(uUri))

	urlText := uUri[len(uUri)-4 : len(uUri)]

	fmt.Println(urlText)
} */
