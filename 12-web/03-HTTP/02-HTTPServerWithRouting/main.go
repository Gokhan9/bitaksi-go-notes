package main

import (
	"fmt"
	"net/http"
)

/*
Bu örneği, bir önceki HTTP sunucu örneğini birden fazla rotayı işleyecek şekilde genişletiyoruz.
Sunucu, URL yoluna bağlı olarak farklı mesajlara yanıt döner.
Kök("/") URL'de "hello world", 2. Kök("/users") URL'de ise "hoşgeldin users" döner.
*/

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello world!")
	})

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hoşgeldin users.")
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error.", err)
	}
}
