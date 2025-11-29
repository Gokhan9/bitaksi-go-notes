package main

import (
	"io"  //* Dosya ve veri akışlarını kopyalamak için kullanılan paket
	"log" //* Hata mesajlarını yazdırmak
	"os"  //* Dosya açma, kapama, oluşturma, silme ve düzenleme.
)

func main() {

	/*
		Dosya Kopyalama (copy a file)
	*/

	//* Kopyalanacak olan Orjinal Dosya açıyoruz
	//* os.Open sadece "OKUMA" modunda açar.
	originalFile, err := os.Open("demo.txt")
	if err != nil {
		log.Fatal(err) //* Dosya yoksa, programı durdurur.
	}
	defer originalFile.Close() //* İşlem sonunda otomatik olarak kapatılır.

	//* Yeni Dosya Oluşturulur.
	newFile, err := os.Create("demo_copy.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer newFile.Close()

	//* originalFile içindeki tüm veriyi newFile içerisine kopyalar.
	//* io.Copy gerçek byte sayısını döner.
	bytesWritten, err := io.Copy(newFile, originalFile)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Copied %d bytes.", bytesWritten) //* Kaç byte kopyalandığını terminalde gösterir.

	//* newFile üzerinde ki buffer'da bekleyen verilerin tamamını diske yazmaya zorlar. Bu, verilerin tam olarak kaydedildiğinden emin olmak için önemli.
	//dosya içeriğini işle(commit)
	//belleği diske boşalt(flush)
	err = newFile.Sync()
	if err != nil {
		log.Fatal(err)
	}
}
