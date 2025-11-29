package main

import "fmt"

// Level adında yeni bir tip tanımlıyoruz (int tabanlı)
// Bu tip, log seviyelerini temsil edecek.
type Level int

const (

	// UNSPECIFIED logs nothing
	// iota bu blokta 0'dan başlar, yani UNSPECIFIED = 0
	UNSPECIFIED Level = iota

	// TRACE logs everything
	// iota burada 1 olur → TRACE = 1
	TRACE

	// INFO logs info, warnings and errors
	// iota burada 2 olur → INFO = 2
	INFO

	// WARNING logs warning and Errors
	// iota burada 3 olur → WARNING = 3
	WARNING

	// Error just logs Errors
	// iota burada 4 olur → ERROR = 4
	ERROR
)

// levels provides the string name of level
// Bu dizi, log seviyelerinin string karşılıklarını tutar.
// Dizinin index sıralaması iota değerleriyle birebir uyumludur:
// 0:"UNSPECIFIED", 1:"TRACE", 2:"INFO", 3:"WARNING", 4:"ERROR"
var levels = [...]string{
	"UNSPECIFIED",
	"TRACE",
	"INFO",
	"WARNING",
	"ERROR",
}

// String returns the string value of level
// String fonksiyonu, Level tipine bir metod ekler.
// Böylece bir Level değerini yazdırmak istediğimizde
// otomatik olarak dizideki doğru string karşılığı döner.
func (l Level) String() string {
	return levels[l]
}

func main() {

	level := TRACE // → enum değeri kullanımı.
	if level == TRACE {
		fmt.Println("TRACE")
	}

	level = INFO // level'i INFO seviyesine değiştiriyoruz

	// Level tipine ait String() metodunu çağırıyoruz.
	// INFO → "INFO"
	fmt.Println(level.String())

}
