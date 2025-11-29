// _Channels_ are the pipes that connect concurrent
// goroutines. You can send values into channels from
// goroutine and receive those values into other goroutines.

package main

import "fmt"

// * https://gobyexample.com/channels

func main() {

	//* Createa a new channel with 'make(chan val-type)'.
	//* channels are typed by the values they convey.
	messages := make(chan string)

	//* Send a value into a channel using the `channel <-`
	//* syntax. Here we send `"ping"` to the `messages` channel
	//* channel we made above, from a new goroutine.
	go func() {
		messages <- "ping"
	}()

	// * The `<-channel` syntax receives a value from the
	// * channel, here we'll receive the `"ping"` message
	// * we sent above and print it out.
	msg := <-messages
	fmt.Println(msg)
}
