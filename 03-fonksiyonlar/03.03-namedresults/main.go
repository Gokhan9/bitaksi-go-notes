package main

import "fmt"

func main() {

	fmt.Println(split(17))

	numTerms, sum := add(1, 3) // add fonksiyonunu 1 ve 3 değerleriyle çağırır; dönen terim sayısını ve toplamı değişkenlere atar.
	println("added:", numTerms, "terms for a total of", sum)
}

//1
// split fonksiyonu: bir tamsayı alır ve iki tamsayı döndürür.
func split(sum int) (x, y int) {
	x = sum * 4 / 7 // x değişkenini verilen sayının 4/7 oranı olarak hesaplar.
	y = sum - x     // y değişkeni kalan miktarı ifade eder; sum - x olarak hesaplanır.
	return
}

//2
func add(terms ...int) (numTerms int, sum int) { // add fonksiyonu değişken sayıda int parametre alır
	for _, term := range terms { // tüm terimler üzerinde döner
		sum += term // her bir terimi toplamına ekler
	}
	numTerms = len(terms) // kaç adet terim var hesaplar.
	return
}
