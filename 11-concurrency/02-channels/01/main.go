// _Channels_ are the pipes that connect concurrent
// goroutines. You can send values into channels from
// goroutine and receive those values into other goroutines.

package main

import "fmt"

// * https://gobyexample.com/channels

func main() {

	//* Createa a new channel with 'make(chan val-type)'.   - `make(chan val-type)` ile yeni bir kanal oluşturuyoruz.
	//* channels are typed by the values they convey. 		- Kanallar, taşıdıkları veri tipine göre türlendirilir.
	messages := make(chan string)

	//* Send a value into a channel using the `channel <-`
	//* Aşağıda yeni bir goroutine açıyoruz ve bu goroutine, `messages` kanalına "ping" string'ini gönderiyor.
	go func() {
		messages <- "ping" // ? "ping" mesajını "messages" kanalına gönderiyoruz.
	}()

	// * Kanaldan veri almak için `<-channel` sözdizimi kullanılır.
	// * Bu satır, kanal üzerinden bir mesaj gelene kadar bekler (blocking).
	// * Yukarıdaki goroutine’in gönderdiği "ping" mesajını alıp `msg` değişkenine atıyoruz.
	msg := <-messages

	fmt.Println(msg) // ? Ekrana "ping" yazdırır.
}
