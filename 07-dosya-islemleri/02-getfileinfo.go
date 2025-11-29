package main

import (
	"fmt" //* ekrana yazı yazdırmak
	"log" //* hata mesajlarını düzenli şekilde yazmak
	"os"  //* dosya açma, kapama, oluşturma, silme ve düzenleme işlemleri.
)

// * Stat fonksiyonu os.FileInfo döndürür.
var (
	fileInfo os.FileInfo //* Dosya bilgilerini tutar
	err      error       //* Oluşabilecek hataları yakalamak.
)

func main() {
	/*
	*Dosya bilgisi almak için
	 */

	//* os.Stat("demo.txt") dosyanın meta bilgilerini döner.
	fileInfo, err := os.Stat("demo.txt")
	if err != nil {
		log.Fatal(err) //* Hata varsa programı durdurur.
	}
	fmt.Println("File name:", fileInfo.Name())                //* Dosya adını yazdırır.
	fmt.Println("size in bytes:", fileInfo.Size())            //* Boyutu byte cinsinden yazdırır.
	fmt.Println("permission:", fileInfo.Mode())               //* Dosya izinlerini yazdırır.
	fmt.Println("last modified:", fileInfo.ModTime())         //* Son değiştirilme zamanını yazdırır.
	fmt.Println("In directory:", fileInfo.IsDir())            //* Dosya mı, klasör mü onu gösterir (true/false)
	fmt.Printf("System interface type: %T\n", fileInfo.Sys()) //* Sistem arayüzünün tipini yazdırır.
	fmt.Printf("System info: %+v\n\n", fileInfo.Sys())        //* Sistem tarafından sağlanan ekstra bilgileri yazdırır.
}
