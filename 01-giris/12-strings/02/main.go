package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// Şifre oluşturma seçeneklerini tutan yapı (Kullanıcı hangi karakterler olsun istiyor?)
type Option struct {
	length    int  //Şifre uzunluğu
	upperCase bool // büyük harf olacak mı?
	lowerCase bool // küçük harf olacak mı?
	numbers   bool // sayi olacak mı?
	specials  bool // özel karakterler olacak mı?
}

// Rastgele sayılar üretmek için seed oluşturuyoruz.
var source = rand.NewSource(time.Now().UnixNano())

// Kullanılabilir karakter kümeleri
const _charsetLowercase = "abcdefghijklmnopqrstuvwxyz"
const _charsetUppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const _charsetNumbers = "0123456789"
const _charsetSpecials = "=-_[.~]!#+&"

// Verilen option ayarlarına göre şifre üretir.
func GeneratePassword(opt Option) (string, error) {

	// Şifreyi tutacak olan slice
	x := make([]byte, opt.length)

	// Başlangıçta boş bir charset oluşturuyoruz (başına nokta koyulmuş)
	// Nokta burada "hiç seçim yapılmadı mı?" kontrolü için kullanılıyor
	charset := "."

	// Kullanıcı büyük harf isterse charset'e eklenir.
	if opt.upperCase {
		charset += _charsetUppercase
	}

	// Kullanıcı küçük harf isterse charset'e eklenir.
	if opt.lowerCase {
		charset += _charsetLowercase
	}

	// Kullanıcı özel karakter isterse eklenir.
	if opt.specials {
		charset += _charsetSpecials
	}

	// Kullanıcı rakam isterse eklenir
	if opt.numbers {
		charset += _charsetNumbers
	}

	// Eğer charset halâ sadece "." ise hiçbir seçenek seçilmemiş demektir.
	if charset == "." {
		// Şifre oluşturulmaz, hata döner.
		return "NON-GENERATED", errors.New("must be at least command to charset.")
	}

	// Seçilen karakter kümesinden rastgele karakterler alarak şifre oluşturuyoruz.
	for i := range x {
		x[i] = charset[source.Int63()%int64(len(charset))]
	}

	// Şifre string olarak döndürülür.
	return string(x), nil
}

func main() {

	//15 karakterlik, tüm terlerde karakter içeren bir şifre isteği
	password, err := GeneratePassword(Option{
		length:    15,
		upperCase: true,
		lowerCase: true,
		specials:  true,
		numbers:   true,
	})

	// Şifreyi yazdır
	fmt.Println(password)

	// Eğer hata oluşmuşsa ekrana yazdır.
	if err != nil {
		fmt.Println(err.Error())
	}
}
