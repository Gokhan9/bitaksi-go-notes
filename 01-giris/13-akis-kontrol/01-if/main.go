package main

import (
	"fmt"
)

func main() {

	isSunny := true
	if isSunny {
		fmt.Println("Enjoy your day") 
	} else {
		fmt.Println("Tomorrow is another day")
	}


	isSaturday := true
	if isSunny && isSaturday {
		fmt.Println("Let's swim outdoor")
	}


	age := 15 // < 		>= 	<=
	if age > 13 {
		fmt.Println("Yaşınız 13'den büyük olduğu için kayıt olabilirsiniz.")
	} else {
		fmt.Println("Sosyal platformlar senin için uygun değil")
	}

	age := 15 
	if age > 13 {
		fmt.Println("yaşınız 13'den büyük olduğu için kayıt olabilirsiniz")
	} else if age < 13 {
		fmt.Println("Sosyal platformlar sana uygun değil")
	} else {
		fmt.Println("sanırım senin yaşın tam sınırda! bi düşünlelim.")
	}


/* 	foo := 1
	if foo == 1 {
		println("bar")
	}
 */

	// if-else

	
		foo := 2

		if foo == 1 {
			println("bar")
		} else {
		 	println("buz")}
	


	// if with initializer

	
		if foo := 2; foo == 1 {
			println("bard")
		} else {
		 	println("buz")}
	
}	