package main

import "fmt"

func main() {

	a, b := swap("gökhan", "cömert") // swap fonksiyonunu çağırıyoruz ve dönen iki string değeri a ve b değişkenlerine alıyoruz.
	fmt.Println(a, b)

	// add fonksiyonunu çağırıyoruz; 1 ve 3 sayıları toplanacak terimlerdir.
	// Fonksiyon bize toplam kaç terim kullanıldığını ve toplam sonucu döndürür.
	numTerms, sum := add(1, 3)
	println("Added:", numTerms, "terms for total of", sum)

}

// 2 String Parametre alır ve yerlerini değişerek geri döner.
func swap(x, y string) (string, string) {
	return y, x
}

//birden fazla belirsiz(variadic) parametre alır. VARIADIC PARAMETERS
//Parametre olarak tüm sayıların toplamını hesaplar ve kaç sayı verildiğini (len) ve toplamını döner.
func add(terms ...int) (int, int) {

	result := 0 // toplamın saklanacağı değişken

	//* Variadic parametreler bir slice olarak alınır.
	// Döngü ile her bir terimi toplama ekliyoruz.
	for _, term := range terms {
		result += term
	}
	return len(terms), result // Kaç terim olduğu ve sonuç toplam döndürülür.
}
