package main

import (
	"fmt"
)

func main() {

	/*
		1. ÖRNEK: "iota" HER SATIRDA ARTAR
	*/
	const (
		A1 = iota // 0 → iota bu blok için 0'dan başlar
		B1 = iota // 1 → bir sonraki satırda 1 olur
		C1 = iota // 2 → bir sonraki satırda 2 olur
	)

	fmt.Println("1:", A1, B1, C1)

	/*
		2. ÖRNEK: "iota" YAZILMASA BİLE DEVAM EDER
	*/
	const (
		A2 = iota // 0 → başlangıç
		B2        // 1 → "B2 = iota" yazılmış gibi davranır
		C2        // 2 → "C2 = iota" yazılmış gibi davranır
	)

	fmt.Println("2:", A2, B2, C2)

	/*
		3. ÖRNEK: "iota + 1" ile BAŞLANGIÇ DEĞERİNİ DEĞİŞTİRME
	*/
	const (
		A3 = iota + 1 // 0 + 1 = 1 → başlangıç 1 oldu
		B3            // 1 + 1 = 2 → iota = 1, yani 2
		C3            // 2 + 1 = 3 → iota = 2, yani 3
	)

	fmt.Println("3:", A3, B3, C3)
}

/*
	iota = Otomatik artan sabit üretme mekanizması

Go’da iota, bir const bloğu içinde sıfırdan başlayan ve her satırda otomatik artan bir sayaçtır.
Amaç: manuel değer vermekle uğraşmadan sıralı sabitler (enum benzeri yapılar) üretmek.

Neden iota var?

Go’da çok sık şu tip sabitlere ihtiyaç duyulur:
-Sıralı durumlar (enum gibi)
-Bit maskeleri
-Flag değerleri
-Sıra numaraları
-Hata kodları

Eğer iota olmasa, her değeri tek tek elle yazmak zorunda kalırdın.

Örneğin iota olmadan:
const (
	Red = 0
	Green = 1
	Blue = 2
)

Ama iota ile:
const (
	Red = iota   // 0
	Green        // 1
	Blue         // 2
)

-Bit Mask (çok önemli kullanım alanı)
iota burada çok iş görür:
const (
	FlagRead = 1 << iota   // 1  (2^0)
	FlagWrite              // 2  (2^1)
	FlagExecute            // 4  (2^2)
)
*/
