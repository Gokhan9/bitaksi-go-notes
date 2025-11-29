package main

import (
	"log" //* Hata mesajlarını yazmamıza yardımcı olur.
	"os"  //* Dosya açma, kapama, oluşturma, silme ve düzenleme işlemleri.
)

func main() {

	//* os.Remove - demo.txt dosyasını silmeye çalışır. Eğer dosya yoksa veya silme izni yoksa hata döner.
	err := os.Remove("demo.txt")
	if err != nil {
		log.Fatal(err) //* Programı sonlandırır.
	}
}
