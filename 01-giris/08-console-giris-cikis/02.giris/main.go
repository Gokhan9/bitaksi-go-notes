package main

import (
	"bufio"   // Kullanıcıdan satır satır veri almak için
	"fmt"     // Ekrana yazdırmak için
	"os"      // Standart giriş/çıkış için
	"strconv" // String → sayı dönüşümü için
	"strings" // Boşluk/alt satır temizlemek için
)

func main() {

	// var s string
	// fmt.Scanln(&s)
	// fmt.Println(s)

	// Reader oluşturulur → klavyeden giriş almak için kullanılır
	reader := bufio.NewReader(os.Stdin)

	// --- METİN ALMA ---
	fmt.Print("Enter text: ")
	str, _ := reader.ReadString('\n') // Kullanıcı Enter'a basana kadar okur
	fmt.Println(str)                  // Alınan metni ekrana yazar

	// --- SAYI ALMA ---
	fmt.Print("Enter a number: ")
	str, _ = reader.ReadString('\n')                         // Sayıyı string olarak alır
	f, err := strconv.ParseFloat(strings.TrimSpace(str), 64) // String → float dönüşümü

	// Hata kontrolü yapılır
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("value of number:", f) // Sayıyı ekrana yazdırır
	}
}

/*
Kodun basit özeti

Kullanıcıdan önce bir metin ister → aynen yazdırır.
Daha sonra bir sayı ister → float64 tipine dönüştürüp ekrana yazdırır.
Eğer dönüşüm sırasında hata olursa (örneğin sayı yerine metin girilirse) hata mesajı gösterir.
*/
