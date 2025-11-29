package main

import "fmt"

/*
	Sabit(Constant) değerlere erişim sağlayabiliriz fakat yeni bir değer atama söz konusu değildir. Hata üretir.
*/
const LuckyNumber = 123
const WelcomeMsg = "Hey, hi! How're you?"

func main() {

	fmt.Println("LuckyNumber: ", LuckyNumber)
	fmt.Println("WelcomeMsg:", WelcomeMsg)

}
