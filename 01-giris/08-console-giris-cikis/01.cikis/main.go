package main

import (
	"fmt"
)

func main() {

	// 3 tane string değişken, 1 int ve 1 bool değişken yaz.
	str1 := "the quick red fox"
	str2 := "jumped over"
	str3 := "the lazy brown dog"
	aNumber := 42
	isTrue := false

	// stringLength değişkenine yazdırılan toplam karakter sayısı gelir.
	stringLength, _ := fmt.Println(str1, str2, str3)

	// yazdırılan stringlenghtleri ekrana yazdırıyoruz.
	fmt.Println("String Length:", stringLength)

	// %v → değeri olduğu gibi yazdırır.
	fmt.Printf("Value of aNumber: %v\n", aNumber)
	fmt.Printf("value of isTrue: %v\n", isTrue)

	// aNumber bir int değer fakat ".2f" float64 formatı istediği için
	// aNumber'ı float64'e çeviriyoruz
	fmt.Printf("value of aNumber as float: %.2f\n", float64(aNumber))

	// %T → veri tipini yazdırır.
	fmt.Printf("DATA TYPES: %T, %T, %T, %T, and %T\n", str1, str2, str3, aNumber, isTrue)

	// fmt.Sprintf → Printf gibi çalışır ama ekrana yazmaz, string döndürür.
	// Burada değişkenlerin tiplerini içeren bir string oluşturup myString'e atıyoruz.
	myString := fmt.Sprintf("Data TYPES AS VAR: %T, %T, %T, %T, and %T\n", str1, str2, str3, aNumber, isTrue)

	fmt.Print(myString)

}
