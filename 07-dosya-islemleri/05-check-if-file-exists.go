package main

import (
	"log" //* Hata mesajları yazabilmek
	"os"  //* dosya açma, kapama, oluşturma, silme, yazma ve düzenleme
)

var (
	fileInfo os.FileInfo //* os.Stat ile alınan dosya bilgilerini tutar.
	err      error       //* Hatalar.
)

func main() {

	/*
		Dosyanın var olup olmadığını kontrol etmek
	*/

	//* Dosya bilgisi almak için os.stat
	//* Eğer dosya yoksa err döner.
	//* os.IsNotExist - Hatanın dosyanın mevcut olmamasından kaynaklanıp kaynaklanmadığını kontrol ediyoruz.
	fileInfo, err := os.Stat("demo.txt")
	if err != nil {
		if os.IsNotExist(err) {
			log.Fatal("file does not exist") //* dosya yoksa program sonlanır.
		}
	}
	log.Println("file does not exist.") //* "file exist'te olabilir."
	log.Println(fileInfo)               //* dosya bilgilerini basar
}
