package main

import (
	"io/ioutil" //* Küçük ve hızlı dosya işlemleri için yardımcı fonksiyonlar içerir (WriteFile, ReadFile vb..)
	"log"       //* Hata mesajlarını düzenli olarak yapar.
)

func main() {
	/*
	* HIZLICA DOSYA YAZMA
	* ioutil.WriteFile → Dosyayı açar, içine yazar ve otomatik olarak kapatır.
	* Kısa ve pratik dosya yazma işlemleri için idealdir.
	 */

	//* "demo.txt" dosyasına "hi\n" içeriğini yazarız.
	//* Dosya yoksa oluşturur, içeriği tamamen değiştirir.
	//* 0666 → Herkes için okuma/yazma
	err := ioutil.WriteFile("demo.txt", []byte("hi\n"), 0666)
	if err != nil {
		log.Fatal(err)
	}
}
