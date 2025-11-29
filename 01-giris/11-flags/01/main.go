package main

import (
	"flag" // Komut satırı argümanları için
	"fmt"
	"os"      // çevre değişkenleri için
	"strconv" // String - Int dönüşümü için
)

func main() {

	// Değişkenleri Tanımla
	var (
		name string
		age  int
		shy  bool
	)

	// -------- FLAG TANIMLAMA --------
	// flag.StringVar(&değişken, "argüman", "varsayılan", "açıklama")
	flag.StringVar(&name, "name", defaultName(), "name of the gopher")
	flag.StringVar(&name, "n", defaultName(), "name of the gopher (shorthand)")

	flag.IntVar(&age, "age", defaultAge(), "age of the gopher")
	flag.IntVar(&age, "a", defaultAge(), "age of the gopher (shorthand)")

	flag.BoolVar(&shy, "shy", defaultShyness(), "is the gopher shy?")
	flag.BoolVar(&shy, "s", defaultShyness(), "is the gopher shy? (shorthand)")

	// Komut Satırı argümanlarını işler
	flag.Parse()

	// Sonuçları yazdırır.
	fmt.Printf("Gopher Stats\nName: %s\nAge: %d\nShy: %t\n", name, age, shy)

}

/////////////////////////////////////////
// Varsayılan değerleri belirleyen fonksiyonlar
/////////////////////////////////////////

func defaultName() string {
	// Ortam değişkeni varsa onu kullanır. (if os.GetEnv)
	if os.Getenv("GOPHER_DEFAULT_NAME") != "" {
		return os.Getenv("GOPHER_DEFAULT_NAME")
	}
	return "Gopher" //yoksa "gopher"
}

func defaultAge() int {
	// GOPHER_DEFAULT_AGE varsa → sayıya çevirilir
	if os.Getenv("GOPHER_DEFAULT_AGE") != "" {
		age, err := strconv.Atoi(os.Getenv("GOPHER_DEFAULT_AGE"))
		if err == nil {
			return age
		}
	}
	// Hata varsa ya da yoksa default
	return 7
}

func defaultShyness() bool {
	// GOPHER_DEFAULT_SHYNESS varsa → boolean'a çevrilir
	if os.Getenv("GOPHER_DEFAULT_SHYNESS") != "" {
		shy, err := strconv.ParseBool(os.Getenv("GOPHER_DEFAULT_SHYNESS"))
		if err == nil {
			return shy
		}
	}
	// Varsayılan çekingen = true
	return true
}
