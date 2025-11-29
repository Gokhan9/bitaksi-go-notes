package main

import (
	"fmt"
	"net/http"
)

// server.go - servemux121.go
func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello %s", r.URL.Path[1:]) //* ResponseWriter içerisine yazdırma işlemi yapıyoruz. Path içerisindeki 1. indexten itibaren olan kısmı alıyoruz.
}

func main() {

	//* Bu bir func fakat "http.handler" içerisine göndereceğimiz bir yapıya sahip değil o yüzden yandaki uyarıyı verir. Biz yukarıda handler() içerisine doğru http yapısını verince kabul eder.
	http.HandleFunc("/", handler)     // (cannot use handler (value of type func()) as func(http.ResponseWriter, *http.Request) value in argument to http.HandleFunc)
	http.ListenAndServe(":9000", nil) //* SERVERI AYAĞA KALDIR VE BU PORTU DİNLEMEYE BAŞLA.

	fmt.Println("web servers")
}
