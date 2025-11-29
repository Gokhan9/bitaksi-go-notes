package main

import "fmt"

func main() {
	a := 10
	b := 20
	// c := 30

	total := a + b
	fmt.Println("total : ", total)
	
	total = total - 5
	fmt.Println("total : ", total)

	total *= 20
	fmt.Println("total : ", total)

	total = a / b
	fmt.Println("total : ", total)

	total = a % b
	fmt.Println("total : ", total)

	total++
	fmt.Println("total : ", total)

	total--
	fmt.Println("total : ", total)
}