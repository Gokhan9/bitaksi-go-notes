package main

import (
	"fmt"
	"net/http"
)

/*
Bu örnekte, 8080 portunu dinleyen basit bir HTTP sunucusu oluşturuyoruz.
Sunucu, kök ("/") URL'sine gelen her istek için "hello world" mesajıyla yanıt verir. http.HandleFunc işlevi, kök URL için bir işleyici işlevi kaydetmek için kullanılır.
*/
func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello world")
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}
}
