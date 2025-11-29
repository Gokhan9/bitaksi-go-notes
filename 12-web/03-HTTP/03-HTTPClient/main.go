package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

/*
http.Client türünü kullanarak bir HTTP istemcisi oluşturuyoruz. İstemci, "https://api.example.com/data" URL'ine bir "Get" isteği atıyoruz. Dönen yanıtı konsola basıyoruz.
*/
func main() {

	client := &http.Client{}

	resp, err := client.Get("https://api.example.com/data")
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("read error", err)
		return
	}
	fmt.Println("Response:", string(body))
}
