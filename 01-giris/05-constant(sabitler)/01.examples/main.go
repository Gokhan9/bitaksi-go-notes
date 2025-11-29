package main

import "fmt"

/*
	Sabitleri "BÜYÜK HARFLE" tanımlamak en doğru ve kullanışlı yöntemdir.
*/
func main() {

	const LENGTH int = 10
	const WIDTH int = 7
	var area int

	area = LENGTH * WIDTH
	fmt.Printf("Value of area: %d", area)
}
