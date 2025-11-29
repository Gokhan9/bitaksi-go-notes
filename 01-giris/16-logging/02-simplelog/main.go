package main

import (
	"errors"
	"flag"
	"io"
	"io/ioutil"
	"log"
	"os"
)

// Log seviyeleri
type Level int

const (
	UNSPECIFIED Level = iota // 0 → Belirsiz (log devre dışı)

	TRACE // 1 → Tüm loglar aktif

	INFO // 2 → Info, Warning, Error aktif

	WARNING // 3 → Warning ve Error aktif

	ERROR // 4 → Sadece Error aktif
)

// Global log nesneleri
var (
	Trace   *log.Logger // Trace seviyesinde loglar
	Info    *log.Logger // Info seviyesinde loglar
	Warning *log.Logger // Warning seviyesinde loglar
	Error   *log.Logger // Error seviyesinde loglar
)

// Logger başlangıcı
func initLog(
	traceHandle io.Writer, // TRACE loglarının yazılacağı hedef
	infoHandle io.Writer, // INFO loglarının yazılacağı hedef
	warningHandle io.Writer, // WARNING loglarının yazılacağı hedef
	errorHandle io.Writer, // ERROR loglarının yazılacağı hedef
	isFlag bool, // true ise log formatı detaylı (tarih, saat, dosya)
) {

	flag := 0
	if isFlag {
		flag = log.Ldate | log.Ltime | log.Lshortfile // Tarih, saat ve kısa dosya/satır numarası eklensin
	}

	// Her log türü için ayrı logger oluşturuluyor
	Trace = log.New(traceHandle, "TRACE: ", flag)
	Info = log.New(infoHandle, "INFO: ", flag)
	Warning = log.New(warningHandle, "WARNING: ", flag)
	Error = log.New(errorHandle, "ERROR: ", flag)
}

// Log seviyesini ayarlayan fonksiyon
func SetLogLevel(level Level) {

	// Tüm logların yazılacağı dosya
	f, err := os.OpenFile("logs.txt", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("error opening log file: %s", err.Error())
	}

	// Seçilen seviyeye göre hangi logların aktif olacağını belirliyoruz
	switch level {

	case TRACE:
		initLog(f, f, f, f, true) // Tüm loglar dosyaya yazılır
		return

	case INFO:
		initLog(ioutil.Discard, f, f, f, true) // TRACE devre dışı, diğer loglar dosyaya yazılır
		return

	case WARNING:
		initLog(ioutil.Discard, ioutil.Discard, f, f, true) // TRACE ve INFO devre dışı, sadece WARNING ve ERROR yazılır
		return

	case ERROR:
		initLog(ioutil.Discard, ioutil.Discard, ioutil.Discard, f, true) // Sadece ERROR logu yazılır
		return

	default:
		initLog(ioutil.Discard, ioutil.Discard, ioutil.Discard, ioutil.Discard, false) // Hepsi kapalı
		f.Close()
		return
	}

}

// Program
func main() {

	// Komut satırından log seviyesi alma (-loglevel 1 gibi)
	logLevel := flag.Int("loglevel", 0, "an integer value (0-4)")
	flag.Parse()

	// Seçilen seviyeyi logger'a uygula
	SetLogLevel(Level(*logLevel))

	Trace.Println("Main started")
	loop()

	err := errors.New("sample error")
	Error.Println(err.Error()) // Her zaman önemli hata
	Trace.Println("Main completed")
}

func loop() {
	Trace.Println("Loop started") // Trace seviyesinde
	for i := 0; i < 10; i++ {
		Info.Println("Counter value is:", i) // Info seviyesinde
	}
	Warning.Println("The counter variable is not being used")
	Trace.Println("Loop completed")
}
