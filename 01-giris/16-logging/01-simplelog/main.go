package main

import (
	"errors"
	"io"
	"io/ioutil"
	"log"
	"os"
)

/* LOGGING NEDEN YAPILIR
1. Hata Teşhisi ve Debugging
2. Uygulama Akışını İzleme
3. Performans ve İzlenebilirlik
4. Güvenlik ve Denetim (Audit)
*/

var (
	Trace   *log.Logger // Ayrıntılı İzleme (DEBUG) logları için logger
	Info    *log.Logger // Genel bilgi logları için logger
	Warning *log.Logger // Uyarı logları için logger
	Error   *log.Logger // Hata logları için logger
)

// en temel yaklaşım - initLog initializes
func initLog(
	traceHandle io.Writer,
	infoHandle io.Writer,
	warningHandle io.Writer,
	errorHandle io.Writer) {

	// flag for defines the logging properties, to log.New
	// Ldate: tarih ekler.
	// Ltime: saat ekler.
	// Lshortfile: kısa dosya adı ve satır numarası ekler.
	flag := log.Ldate | log.Ltime | log.Lshortfile

	// create log.Logger objects
	// Her LOGGER için farklı bir çıktı (io.Writer) atanır.
	Trace = log.New(traceHandle, "TRACE:", flag)
	Info = log.New(infoHandle, "INFO:", flag)
	Warning = log.New(warningHandle, "WARNING:", flag)
	Error = log.New(errorHandle, "ERROR:", flag)
}

func main() {

	// Logların nereye yazılacağını belirliyoruz.
	// Trace: Discard - hiç yazmaz.
	// Info & Warning: - Stdout - konsola yazar.
	// Error: - hata çıktısında yazılır.
	initLog(ioutil.Discard, os.Stdout, os.Stdout, os.Stderr)

	Trace.Println("Main started") // Trace log çıktısı yok, DİSCARD
	loop()                        // loop fonksiyonu çalışır.

	// yeni bir hata oluşturup logluyoruz.
	err := errors.New("Sample error")
	Error.Println(err.Error())
	Trace.Println("Main completed")
}

func loop() {
	Trace.Println("Loop started") // Trace görünmez çünkü Discard
	for i := 0; i < 10; i++ {
		// Sayaç değerini Info seviyesinde logla
		Info.Println("Counter value is:", i)
	}

	Warning.Println("The counter variable is not being used") // Uyarı logu
	Trace.Println("Loop completed")
}
