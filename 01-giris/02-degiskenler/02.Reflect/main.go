package main

import (
	"fmt"
	"reflect"
)

type Person struct {
	Name string
	Age int
}

func main() {

	p := Person{Name: "Alice", Age: 30}
	t := reflect.TypeOf(p)
	fmt.Println("Struct type: ", t.Name())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Printf("Field %d: %s (type: %s)\n", i, field.Name, field.Type)
	}

	v := reflect.ValueOf(p)
	for i := 0; i < v.NumField(); i++ {
		fieldValue := v.Field(i)
		fmt.Printf("Field %d value: %v\n", i, fieldValue.Interface())
	}

}