package main

import (
	"fmt"
	"net/http"
	"strconv"
)

// "HUMAN" adında bir struct tanımladık.
type Human struct {
	FName string
	LName string
	Age   int
}

// STURCT'IN HANDLER GİBİ DAVRANABİLMESİNİ SAĞLAR
func (hum Human) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	// * TEMEL ÖRNEK
	hum.FName = "John"
	hum.LName = "Doe"
	hum.Age = 30

	// * BONUS

	// * EK BİLGİ ALMAK İÇİN AŞAĞIDAKİ ÇAĞRILAR YAPILABİLİR.
	// ? NOT: URL'e gelen her çağrı için konsol ekranında çıktı gösterecektir.
	// * ÖRNEK ÇAĞRI: http://localhost:4000/products.go?xID=3

	// * FORMU PARSE ETMEK İÇİN
	r.ParseForm()

	// * SUNUCUDAN FORM BİLGİSİ ALMAK İÇİN
	fmt.Println(r.Form)

	// * URL'in PATH BİLGİSİNİ ALMAK İÇİN
	fmt.Println("URL PATH:", r.URL.Path)

	// * URL'İN ŞEMA BİLGİSİNİ ALMAK İÇİN
	fmt.Println("schema:", r.URL.Scheme)

	// * URL_Long BİKTİSİNİ ALMAK İÇİN
	fmt.Println("url_long", r.Form["url_long"])

	// * HTML ÇIKTIYI EKRANA YAZ.
	fmt.Fprint(w, "<table><tr><td><b>Ad</b></td><td><b>Soyad</b></td><td><b>Yaş</b></td></tr><tr><td>"+hum.FName+"</td><td>"+hum.LName+"</td><td>"+strconv.Itoa(hum.Age)+"</td></tr><tr></tr><tr></tr><tr><td><b>Path</b></td><td>"+r.URL.Path+"</td></tr></table>")

	// * AÇIK HALİ

}

func main() {
	var hum Human
	err := http.ListenAndServe("localhost:4000", hum)

	checkError(err)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
