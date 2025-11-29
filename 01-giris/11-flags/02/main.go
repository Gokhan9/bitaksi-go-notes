package main

import (
	"flag" // Komut satırı argümanlarını (flags) okumak için kullanılan paket
	"fmt"
)

// cmdflags örneği:		-filename=applog	-loglevel=2		-enable		-num=50  10 20 30 test

func main() {

	// Bir STRING flag tanımlıyoruz.
	// --filename=deger şeklinde kullanılır.
	// varsayılan deger: "logfile"
	// Açıklama: "File name for the log file."
	fileName := flag.String("filename", "logfile", "File name for the log file.")

	// Bir INTEGER flag tanımı.
	// --logLevel = 2
	// varsayılan değer = 0
	logLevel := flag.Int("logLevel", 0, "An integer value for level (0-4)")

	// Bir BOOLEAN flag
	// --enable (true olur)
	// varsayılan değer = false
	isEnable := flag.Bool("enable", false, "A boolean value for enabling log options.")

	// num isimli değişken oluşturuyoruz
	var num int

	// Bind the flag to a variable -AÇIKLAMASI: BAYRAĞI BİR DEĞİŞKENE BAĞLAYIN DEMEK.

	/*
			Bu flag doğrudan num değişkenine bağlanıyor.
		 	--num=50 şeklinde kullanılır.
			Varsayılan = 25
	*/
	flag.IntVar(&num, "num", 25, "An integer value")

	// Parse parses flag definitions from the argument list. -AÇIKLAMASI: Parse, argüman listesinden bayrak tanımlarını ayrıştırır.
	flag.Parse()

	// Get the values from pointers. -AÇIKLAMASI: Değerleri işaretçilerden al
	/*
		Pointer döndüren flaglardan değer çekmek için * kullandık.
	*/
	fmt.Println("filename: ", *fileName)
	fmt.Println("loglevel: ", *logLevel)
	fmt.Println("isEnable: ", *isEnable)

	// Get the value from a variable
	/*
		num pointer değildir, normal değişken → direkt yazılır
	*/
	fmt.Println("num: ", num)

	// Args returns the non-flag command-line arguments.
	/*
		Flag'ler dışında kalan tüm extra argümanları döner.
		Örneğin: 10 20 30 test
	*/
	args := flag.Args()
	if len(args) > 0 {
		fmt.Println("The non-flag command-line arguments are:")
		//print the arguments
		for _, v := range args {
			fmt.Println(v)
		}
	}
}
