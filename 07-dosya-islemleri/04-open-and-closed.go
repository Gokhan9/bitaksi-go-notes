package main

import (
	"log" //* hata mesajlarını düzenli bir şekilde yazdırmak
	"os"  //* dosya açma, kapama, oluşturma, silme ve düzenleme işlemleri
)

func main() {

	/*
	*Dosyaları Açma ve Kapama İşlemi
	 */

	//* Dosyayı salt okunur(read-only) olarak açmak
	//* os.Open varsayılan olarak sadece okuma modunda açar.
	file, err := os.Open("demo.txt")
	if err != nil {
		log.Fatal(err) //* Dosya yoksa veya erişim yoksa hata döner
	}
	file.Close() //* Dosya açıldıktan sonra mutlaka kapatılır..

	//* OpenFile çok seçenekli dosya açma yöntemidir.
	//* İkinci parametre dosya açılış amacına(moduna) ayarlanır.  (os.O_APPEND → Dosya sonuna veri ekleme modunda açar.)
	//* Üçüncü parametre dosya izinlerini belirler. (0666 → herkes için okuma/yazma izni).
	file, err = os.OpenFile("demo.txt", os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err) //* Açma sırasında hata olursa program durdurulur.
	}
	file.Close() //* İşlem bittiğinde dosyayı kapatıyoruz.

	/*
		openfile() ikinci parametre tipleri

		os.O_RDONLY : SADECE OKUMA
		os.O_WRONLY : SADECE YAZMA
		os.O_RDWR : OKUMA VE YAZMA
		os.O_APPEND : DOSYANIN SONUNA EKLE
		os.O_CREATE : DOSYA YOKSA OLUŞTUR
		os.O_TRUNC : AÇILIRKEN DOSYAYI KES

		Bu ayarlar birden fazla da kullanılabilir.

		-> os.O_CREATE|os.O_APPEND
		-> os.O_CREATE|os.O_TRUNC|os.O_WRONLY


	*/
}
