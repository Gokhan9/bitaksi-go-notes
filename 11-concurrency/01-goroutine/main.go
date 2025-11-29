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

	// * Basic goroutines
	// * "abcGen" fonksiyonunu yeni bir goroutine olarak başlatır.
	// * Bu func. arka planda çalışır, ana program onu beklemez.
	go abcGen()
	println("this comes first")        // Ana program önce bunu yazdırır, ekranda genellikle "ÖNCE" bu satır görülür.
	time.Sleep(100 * time.Millisecond) // Program çok hızlı bittiği için goroutine'in çalışması için kısa bir sleep(uyku) ekliyoruz. yoksa program sonlanabilir.

	//* Parallelism with Goroutines
	// GOMAXPROCS, Go runtime'ın aynı anda kaç "OS THREAD(CPU)" çalıştırabileceğini belirler. Burada 8 çekirdeğe kadar "paralel" çalışma izni verilmiş.
	//* GOMAXPROCS değişkeni, kullanıcı düzeyinde ki Go kodunu eşzamanlı olarak uygulayan işletim sistemi iş parçacığı sayısını belirler.
	runtime.GOMAXPROCS(8)

	/*
		Bir mantıksal işlemciden daha fazlasını eklemek önerilmez, ancak goroutineler paralel olarak çalıştırmak isterseniz, Go,
			"GOMAXPROCS" çevre değişkeni veya çalışma zamanı işleviyle daha fazla bilgi ekleme olanağı sağlar.
	*/

	// ? Tekrar goroutine olarak başlatıyoruz, bu sefer GOMAXPROCS arttığı için paralellik sağlanır.
	go abcGen()
	println("this comes first")
	time.Sleep(100 * time.Millisecond)
}

// * BASIC GOROUTINE EXAMPLE
func abcGen() {

	// * 'a' harfinden 'z' harfine kadar tüm harfleri sırayla yazdırır. Her iterate sırasında bir harf yazdırılır.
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
