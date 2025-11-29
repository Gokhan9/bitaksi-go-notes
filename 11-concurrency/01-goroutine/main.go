package main

import (
	"runtime"
	"time"
)

/*
*Goroutines nedir?

-Goroutine, go kelimesi ile başlatılan hafif bir iş parçacığıdır ve bağımsız çalışır.
-Çok ucuz, binlerce hatta yüzbinlerce çağırılabilir.
-Thread değildir. (İşletim sistemi seviyesinde değil.)
*-Bir tane thread altında binlerce goroutine çalışabilir.
-Çok ucuz bir thread gibi düşünülebilir.

*İletişim

İletişim için bizim girdiye ihtiyacımız vardır.
Goroutine'ler arasında iletişim için kanallar (channels) nasıl kullanılır.?

*/

func main() {

	// * basic goroutines
	go abcGen()
	println("this comes first")
	time.Sleep(100 * time.Millisecond)

	//* parallelism with goroutines
	runtime.GOMAXPROCS(8) //* GOMAXPROCS değişkeni, kullanıcı düzeyinde ki Go kodunu eşzamanlı olarak uygulayan işletim sistemi iş parçacığı sayısını belirler.

	// * Bir mantıksal işlemciden daha fazlasını eklemek önerilmez, ancak goroutineler paralel olarak çalıştırmak isterseniz, Go,
	// *"GOMAXPROCS" çevre değişkeni veya çalışma zamanı işleviyle daha fazla bilgi ekleme olanağı sağlar.
	go abcGen()
	println("this comes first")
	time.Sleep(100 * time.Millisecond)
}

// * BASIC GOROUTINE EXAMPLE
func abcGen() {

	for l := byte('a'); l <= byte('z'); l++ {
		println(string(l))
	}
}

// * PARALLELISM EXAMPLE
func abcGen() {

	for l := byte('a'); l <= byte('z'); l++ {
		println(string(l))
	}
}
