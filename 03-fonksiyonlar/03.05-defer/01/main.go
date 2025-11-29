package main

import (
	"fmt"
	"io/ioutil"
	"os"
)

// Bir dosya adı alır ve o dosyanın içeriğini []byte olarak döndürür.
func ReadFile(filename string) ([]byte, error) {
	//filename adında bir dosya açmaya çalışır, eğer bir hatayla karşılaşırsa "panic" ile programı durdurur. Hata durumunda program direkt çöker.
	f, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer f.Close()          // Fonksiyon bitmeden hemen önce dosyanın kapatılmasını garanti eder.
	return ioutil.ReadAll(f) // Dosyanın tamamını okur ve []byte olarak geri döner.
}

func main() {
	f, _ := ReadFile("test.txt") //readfile dosyasını çağırır ve içeriği okumaya çalışır.
	fmt.Printf("%s", f)
	fmt.Println(string(f)) // byte dizisini string'e çevirerek dosya içeriğini düzgün şekilde ekrana basar.
}

// defer bir fonksiyonda en son çalışacak olan işlemi belirtir.
// Genellikle dosya kapatma, kilit bırakma gibi temizleme işler için kullanılır.
