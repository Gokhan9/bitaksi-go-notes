package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name string
	Age  int
}

// *Encode nedir? - Bir struct’ı JSON string’e çevirmek - "MARSHAL" ve "UNMARSHAL" anahtar kelimeleri. "json.Marshal/encoder.Encode" ve "json.Unmarshal/decoder.Decode"
func main() {

	p := Person{Name: "AYŞE", Age: 21}

	jsonData, _ := json.Marshal(p) //encode
	fmt.Println(string(jsonData))
}

// *Decode nedir? - Encode edilmiş bir veriyi asıl haline geri çevirmek / çözmek.

func main() {

	jsonData := []byte(`{"Name":"Ali","Age":25}`)

	var p Person
	json.Unmarshal(jsonData, &p) //decode

	fmt.Println(p.Name, p.Age)
}
