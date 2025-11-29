package main

import (
	"log" //* Hata ve bilgi mesajlarını yazdırmak.
	"os"  //* Dosya açma, kapama, oluşturma, silme ve düzenleme
)

func main() {

	/*
		Byte'ları bir dosyaya yazın (write bytes to file)
	*/

	//* demo.txt dosyasını (write-only) bir dosya olarak aç
	//* os.O_WRONLY - Write Only modunda aç
	//* os.O_TRUNC - Dosya açılırken var olan içeriği tamamen sil
	//* os.O_CREATE - Dosya yoksa oluştur.
	file, err := os.OpenFile("demo.txt", os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0666)
	if err != nil {
		log.Fatal(err) //* Dosya açılamazsa programı durdurur
	}
	defer file.Close() //* İşlem sonunda dosyayı kapatır.

	//* Dosyaya yazılacak byte dizisi
	byteSlice := []byte("Bytes\n")

	//* Write fonksiyonu "byteSlice" içindeki veriyi dosyaya yazar. Dönen değer kaç byte yazıldığını belirtir.
	bytesWritten, err := file.Write(byteSlice)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Wrote %d bytes.\n", bytesWritten) //* Kaç byte terminalde yazar.
}
