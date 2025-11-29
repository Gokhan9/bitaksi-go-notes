package main

import "fmt"

/*
	Sabit bir değeri değiştirmeye çalıştık ve "Error: Cannot assign to LuckyNumber" hatasını aldık.
*/
const LuckyNumber = 123

func main() {

	// Attempting a reassing value
	LuckyNumber = 100 // Error: Cannot assign to LuckyNumber
	fmt.Println(LuckyNumber)
}