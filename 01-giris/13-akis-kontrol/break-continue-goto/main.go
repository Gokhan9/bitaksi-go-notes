package main

import (
	"fmt"
	"time"
	
)

func main() {
	
	i := 0
	for {
		if i >= 3 {
			break
		}
		fmt.Println("value of is a:", i)
		i++
	}

	s := 0
	for {
		if s >= 5 {
			break
		}
		fmt.Println("is is", s)
		s++
		time.Sleep(1000 * time.Millisecond)

	}
	fmt.Println("Break HAPPENED")

		//continue
	for i := 0; i < 7; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println("Odd:", i)
	}

	//test
	test := 0
	for {
		test += 1
		if test > 10 {
			break
		}
		if test == 5 {
			continue
		}

		fmt.Println(test)
		time.Sleep(300 * time.Millisecond)
	}
}