package main

import (
	"log" //* Hata mesajlarını düzenli şekilde yazmak için log paketini içe aktarıyoruz.
	"os"  //* Dosya açma, kapama, oluşturma, silme ve düzenleme işlemleri.
)

var (
	newFile *os.File //* Oluşturulacak dosyanın referansını tutacak değişken.
	err     error    //* İşlem sırasında oluşabilecek hataları yakalamak için kullanılan değişken
)

func main() {

	//* "os.Create" ile fonksiyonu verilen isimde dosya oluşturuyoruz.
	newFile, err = os.Create("demo.txt")
	if err != nil {
		log.Fatal(err)
	}
}
