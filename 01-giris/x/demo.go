package main

import (
	"errors"
	"math/rand"
	"time"
)

type Option struct {
	length    int  //Şifre uzunluğu
	upperCase bool // büyük harf olacak mı?
	lowerCase bool // küçük harf olacak mı?
	numbers   bool // sayi olacak mı?
	specials  bool // özel karakterler olacak mı?
}

var source = rand.NewSource(time.Now().UnixNano())

const _charsetLowercase = "abcdefghijklmnopqrstuvwxyz"
const _charsetUppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const _charsetNumbers = "0123456789"
const _charsetSpecials = "=-_[.~]!#+&"

func GeneratePassword(opt Option) (string, error) {

	x := make([]byte, opt.length)

	charset := "."

	if opt.upperCase {
		charset += _charsetUppercase
	}

	if opt.lowerCase {
		charset += _charsetLowercase
	}

	if opt.numbers {
		charset += _charsetNumbers
	}

	// Kullanıcı özel karakter isterse eklenir.
	if opt.specials {
		charset += _charsetSpecials
	}

	if charset == "" {
		return "NON-GENERATED", errors.New("must be at least command to charset.")
	}

	// Seçilen karakter kümesinden rastgele karakterler alarak şifre oluşturuyoruz.
	for i := range x {
		x[i] = charset[source.Int63()%int64(len(charset))]
	}

	return string(x), nil

}

/* func main() {
	password, err := GeneratePassword(Option{
		length:    15,
		upperCase: true,
		lowerCase: true,
		specials:  true,
		numbers:   true,
	})

	fmt.Println(password)

	if err != nil {
		fmt.Println(err.Error())
	}
} */
