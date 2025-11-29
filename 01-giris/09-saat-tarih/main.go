package main

import (
	"fmt"
	"time"
)

func main() {

	// Belirli bir tarihi manuel olarak oluşturuyoruz.
	// 10 Kasım 2016, 20:00, UTC
	t := time.Date(2016, time.November, 10, 20, 0, 0, 0, time.UTC)
	fmt.Printf("Go launch at %s\n", t) // " %s " → zamanı string şeklinde yazdırır. " \n " → yeni satır.

	fmt.Println("------")

	// Şuan ki zamanı alır
	now := time.Now()
	fmt.Printf("The time now is %s\n", now)

	fmt.Println("------")

	// Tarihe 1 gün ekleme (AddDate(yıl, ay, gün))
	tomorrow := t.AddDate(0, 0, 1)

	fmt.Printf("Tomorrow is %v, %v, %v, %v\n",
		tomorrow.Weekday(), // Perşembe → Cuma
		tomorrow.Month(),   // Kasım
		tomorrow.Day(),     // 11
		tomorrow.Year())    // 2016

	fmt.Println("------")

	// Format Şablonu
	longFormat := "Monday, January 2, 2006"
	fmt.Println("Tomorrow is", tomorrow.Format(longFormat))
	// ➜ Örnek çıktı: "Friday, November 11, 2016"

	fmt.Println("-----")

	//Kısa Formatlama
	shortFormat := "1/2/06"
	fmt.Printf("Tomorrow is %s\n", tomorrow.Format(shortFormat))
	// ➜ "11/11/16"
}

/*

- %s\n gibi formatlar ne anlama gelir?

Go’da fmt.Printf() içinde kullanılan FORMATLAYICILAR:

AÇIKLAMALARI
%s  ➜ string yazdırır
%v	➜ değişkeni varsayılan formatında yazdırır
%d	➜ integer (tam sayı)
%f	➜ float sayı
%t	➜ boolean
\n	➜ yeni satır (newline)

✔ %s

Zaman (time.Time) nesnesini string olarak yazdırır.

Örnek:
"2016-11-10 20:00:00 +0000 UTC"

✔ \n : Yeni satıra geçmek için kullanılır.

✔ %v : Zamanın içindeki weekday, month, day, year gibi değerleri normal yazdırır.


✅ Kısaca özet

Bu kod:

Sabit bir tarih oluşturur.
Şu anki zamanı alır.
Ay, gün, haftanın günü gibi bilgileri gösterir.
Tarihe 1 gün ekler.
O tarihi uzun ve kısa formatlarda yazdırır.

*/
