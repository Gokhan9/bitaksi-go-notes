package main

import (
	"runtime"
	"time"
)

/*
	Kanal Nedir?

	Kanallar, iki goroutine'nin arasında bir bağlantı sağlayarak, iletişim yapmalarını sağlar.

	KANAL OLUŞTURMAK:
	ch := make(chan string)

	VERİ GÖNDERMEK:
	ch <- "ping"

	VERİ ALMAK: (ok işareti veri yönünü gösterir.)
	v := <-ch

	NOT:
	- Kanallar tip bazlıdır. Yani sadece belirli bir tipte veri gönderebilir ve alabilirler.
	- Kanallar bloklayıcıdır. Yani bir goroutine, kanal üzerinden veri gönderirken veya alırken, diğer goroutine'lerin tamamlanmasını bekler.
*/

func main() {

	// ----------------------------------------------------
	// *1) GOROUTINES + CHANNELS + DONE CHANNEL
	// ----------------------------------------------------

	runtime.GOMAXPROCS(8)   // Goroutine'nin aynı anda kullanabileceği OS Thread(CPU) sayısı 8.
	ch := make(chan string) // HARFLERİN İLETİLECEĞİ STRING KANAL
	doneCh := make(chan bool)

	go abcGen(ch)          // Harf üreten goroutine
	go printer(ch, doneCh) // Harfleri yazdıran goroutine

	println("this comes first!") // Ana program önce bunu yazdırır.

	<-doneCh // Ana program, "doneCh" kanalından bir değer gelene kadar bekler. "printer" goroutine tamamlandığında "doneCh kanalına true" gönderir.

	// ----------------------------------------------------
	// *2) BASIC CHANNEL EXAMPLE
	// ----------------------------------------------------

	runtime.GOMAXPROCS(8)   // Goroutine'nin aynı anda kullanabileceği OS Thread(CPU) sayısı 8.
	ch := make(chan string) // HARFLERİN İLETİLECEĞİ STRING KANAL

	go abcGen(ch)  // Harf üreten goroutine
	go printer(ch) // Harf yazdırır (sonsuz döngüde)

	println("this comes first!")       // Ana program önce bunu yazdırır.
	time.Sleep(100 * time.Millisecond) // "doneCh" yok, program kapanabilir diye "sleep" ekledik.

	// ----------------------------------------------------
	// *3) LOOPING OVER CHANNEL EXAMPLE
	// ----------------------------------------------------

	runtime.GOMAXPROCS(8)     // Aynı anda kullanılacak OS THREAD SAYISI
	ch := make(chan string)   // HARFLERİN İLETİLECEĞİ STRING KANAL
	doneCh := make(chan bool) // İŞLEMİN BİTTİĞİNİ BİLDİRMEK İÇİN KANAL

	go abcGen(ch)              // Harf üreten goroutine
	go printerLoop(ch, doneCh) // Kanal kapanana kadar range ile okuyan printer.

	println("this comes first!")

	<-doneCh // printerLoop tamamlanana kadar bekle
}

// basic channels
func abcGen(ch chan string) {
	for l := byte('a'); l <= byte('z'); l++ {
		ch <- string(l)
	}
}

func printer(ch chan string) {
	for { // sonsuz döngü
		println(<-ch) // kanaldan gelen her harfi yazar.
	}
}

// looping over a channels
func abcGen(ch chan string) {
	for l := byte('a'); l <= byte('z'); l++ {
		ch <- string(l) // kanala harf döner
	}
	close(ch) // kanalı kapatır.
}

func printer(ch chan string, doneCh chan bool) {
	for l := range ch { // ch içini kanal kapanana kadar okur
		println(l)
	}

	doneCh <- true // iş bitti sinyali.
}

// * EXAMPLE
func abcGen(ch chan string) {
	for l := byte('a'); l <= byte('z'); l++ {
		ch <- string(l)
	}
}
