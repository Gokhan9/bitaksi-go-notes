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
	- Kanallar tip bazlıdır. Yani sadece belirli bir tipte veri gönderebilir ve alabilirler
	- Kanallar bloklayıcıdır. Yani bir goroutine, kanal üzerinden veri gönderirken veya alırken, diğer goroutine'lerin tamamlanmasını bekler.
*/

func main() {

	runtime.GOMAXPROCS(8)
	ch := make(chan string)
	doneCh := make(chan bool)
	go abcGen(ch)
	go printer(ch, doneCh)
	println("this comes first!")
	<-doneCh

	// * Basic channels

	runtime.GOMAXPROCS(8)
	ch := make(chan string)
	go abcGen(ch)
	go printer(ch)
	println("this comes first!")
	time.Sleep(100 * time.Millisecond)

	// * looping over a channels

	runtime.GOMAXPROCS(8)
	ch := make(chan string)
	doneCh := make(chan bool)
	go abcGen(ch)
	go printerLoop(ch, doneCh)
	println("this comes first!")
	<-doneCh
}

// basic channels
func abcGen(ch chan string) {
	for l := byte('a'); l <= byte('z'); l++ {
		ch <- string(l)
	}
}

func printer(ch chan string) {
	for {
		println(<-ch)
	}
}

// looping over a channels
func abcGen(ch chan string) {
	for l := byte('a'); l <= byte('z'); l++ {
		ch <- string(l)
	}
	close(ch)
}

func printer(ch chan string, doneCh chan bool) {
	for l := range ch {
		println(l)
	}

	doneCh <- true
}

// * EXAMPLE
func abcGen(ch chan string) {
	for l := byte('a'); l <= byte('z'); l++ {
		ch <- string(l)
	}
}
