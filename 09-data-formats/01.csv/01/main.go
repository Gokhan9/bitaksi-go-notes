package main

/*
* Programın Kullanım Amacı

-CSV dosyasını tamamen belleğe almak
-Her satırı işlemek
-Kolonları görmek/debug yapmak
-CSV formatını doğrulamak
*/
import (
	"encoding/csv" //* CSV dosyalarını okumak/yazmak için kullanılan paket
	"log"          //* Loglama yapmak
	"os"           //* Dosya işlemleri (açma,kapama,okuma)
)

func main() {

	//* "data.csv" adlı dosyayı açıyoruz. "os.Open" okuma modunda açar.
	f, err := os.Open("data.csv")
	checkError(err) // ! Dosya açılmazsa program burada durur.

	///* Dosyayı satır satır okumak.
	r := csv.NewReader(f)

	//* r.Read() → DOSYADAN BİR SATIR OKUR
	//* Burada genellikle "HEADER" satırını (SÜTUN İSİMLERİNİ) atlamak için kullanılır.
	r.Read()

	//* Tüm "CSV" satırlarını slice "([][]string)" olarak okuyoruz.
	records, err := r.ReadAll()
	checkError(err)

	//* Okunan her satırı tek tek ekrana yazdırıyoruz.
	for _, row := range records {
		printRow(row)
	}
}

// ? Bir CSV satırındaki(row) tüm sütunları(column) yazdırır.
func printRow(row []string) {
	log.Printf("len(row): %d\n", len(row))
	for i, col := range row {
		log.Printf("[%d]: %s\n", i, col)
	}
}

// ! PROGRAM AÇILMAZSA HATA DÖNECEK VE PROGRAMI SONLANDIRACAK OLAN METOD.
func checkError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
