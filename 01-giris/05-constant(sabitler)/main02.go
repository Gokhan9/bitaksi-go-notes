package main

import "fmt"

type Brand string

const (
	FACEBOOK  Brand = "Facebook"
	MICROSOFT Brand = "Microsoft"
	GOOGLE    Brand = "Google"
	SAFEBOX   Brand = "Safebox"
)

func PrintBrand(brand Brand) {
	fmt.Println(brand)
}

func main() {

	PrintBrand(GOOGLE)
	PrintBrand(SAFEBOX)
	PrintBrand(FACEBOOK)
	PrintBrand(SAFEBOX)

	//Compile Error: undefined: VERIZON
	//PrintBrand(VERIZON) ❌ Tanımlanmamış sabit hatası

	//Compile Error: cannot use 25 (type int) as type Brand in function argument
	//PrintBrand(25) ❌ Yanlış tip hatası
}

/*
	Neden faydalı?
	- enum benzeri bir yapı oluşturur.
	- hataları compile-time'da yakalar.
	- sadece izin verilen değerleri kullanır.
	- kodun anlamı güçlenir.
*/
