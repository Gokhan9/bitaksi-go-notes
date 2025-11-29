package main

import (
	"fmt"
	"runtime"
)

func main() {

	// 1.Örnek

	foo := 2
	switch {
	case foo == 1:
		println("bir")
	case foo == 2:
		println("iki")
	case foo > 3:
		println("üc'ten büyük bir değer.")
	}

	switch foo := 1; foo {
	case 1:
		println("one")
	case 2:
		println("two")
	}

	var puan float64
	fmt.Println("Son sınav puanınızı giriniz: ")
	fmt.Scanf("%v", &puan)
	switch {
	case puan <= 59:
		fmt.Println("Dereceniz F")
	case puan <= 69:
		fmt.Println("Dereceniz C")
	case puan <= 79:
		fmt.Println("Dereceniz D")
	case puan <= 89:
		fmt.Println("Dereceniz B")
	case puan <= 100:
		fmt.Println("Dereceniz A")
	default:
		fmt.Println("Lütfen 100'den küçük ya da büyük değer giriniz.")
	}

	//
	letter := "x"
	switch letter {
	case "x":
		fmt.Println("x")
	case "a", "b", "c":
		fmt.Println("çoklu bir a,b,c görevidir...")
	default:
		fmt.Println("bu görevi tanımlayamadık")
	}

	//
	fmt.Print("Go runs go")
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("OS X.")
	case "linux":
		fmt.Println("Linux")
	default:
		fmt.Printf("%s.", os)
	}
}
