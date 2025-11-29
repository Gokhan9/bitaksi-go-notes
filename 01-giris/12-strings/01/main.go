package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Yeni bir rastgele sayı kaynağı oluşturuyoruz.
// time.Now().UnixNano() → her çalıştırmada farklı bir seed üretir.
// Böylece oluşturulan şifreler her zaman farklı olur.
var source = rand.NewSource(time.Now().UnixNano())

// Şifre oluşturmak için kullanılacak karakterlerin listesi. → Küçük harfler + büyük harfler + rakamlar
const _charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Bu fonksiyon verilen uzunlukta rastgele bir şifre üretir.
func GeneratePassword(length int) string {
	// length uzunluğunda bir byte slice oluşturuyoruz.
	x := make([]byte, length)
	for i := range x {
		x[i] = _charset[source.Int63()%int64(len(_charset))] // Rastgele sayı üret → charset uzunluğuna göre mod al → karakter seç
	}
	return string(x) // byte slice → string dönüşümü yapıp şifreyi döndürüyoruz.
}

func main() {
	fmt.Println(GeneratePassword(15)) // 15 karakter uzunluğunda rastgele şifre oluştur ve ekrana yazdır

}
