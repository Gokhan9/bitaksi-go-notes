package main

import (
	"fmt"
)

func SplitValues(f func(sum int) (int, int)) {
	x, y := f(35)
	fmt.Println(x, y)

	x, y = f(50)
	fmt.Println(x, y)
}

func main() {

	a, b := 5, 8 // hesaplamada kullanılacak iki dış değişken

	//* fn adında anonim bir fonksiyon oluşturuluyor. Bu fonksiyon sum değerini alıp x ve y şeklinde iki sonuç dönüyor.
	// İçeride dışarıda ki a ve b değişkenlerini kullanır. (closure)
	fn := func(sum int) (int, int) {
		x := sum * a / b // sum değerinin a/b oranına göre bir kısmı hesaplanır.
		y := sum - x     // y kalan kısımdır.
		return x, y
	}
	SplitValues(fn) // fn fonksiyonu SplitValues'e gönderilir ve içeride 35 ve 50 için çalıştırılır.

	x, y := fn(20)    // fn fonksiyonu bu kez doğrudan 20 ile çağrılır.
	fmt.Println(x, y) // 20 için hesaplanan x ve y değerleri yazdırılır.
}
