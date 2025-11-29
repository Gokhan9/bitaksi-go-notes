package main

import (
	"fmt"
	"reflect"
)

func main() {

	var x float64 = 3.14

	//tür, değer, kind
	t := reflect.TypeOf(x)
	fmt.Println("Type: ", t)

	v := reflect.ValueOf(x) //değeri döner – set edilemez
	fmt.Println("Value of: ", v)
	fmt.Println("Kind: ", v.Kind())

	if v.Kind() == reflect.Float64 {
		fmt.Println("x is a float64.")
	}

	// Değiştirme Kısmı

	p := reflect.ValueOf(&x) //adresi döner
	e := p.Elem()            //asıl değere ulaşılır – set edilebilir

	if e.CanSet() {
		e.SetFloat(2.71)
		fmt.Println("modified value of x: ", x)
	}
}

