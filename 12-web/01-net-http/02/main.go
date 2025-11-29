package main

// * İLERİ SEVİYE STRUCT İLE KULLANIM
import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/big"
	"net/http"
	"strings"
)

// Tour yapısı sunucudan gelecek JSON'u karşılamak için tanımlanmış.
type Tour struct {
	Name, Price string
}

func main() {
	//*json olarak işleyecez
	url := "http://services.explorecalifornia.org/json/tours.php"

	content := contentFromServer(url) //? Sunucudan gelen ham içeriği alıyoruz(string)
	//fmt.Println("Raw content:", content)

	tours := toursFromJSON(content) //? JSON içeriğini []Tour yapısına dönüştürüyoruz.

	//* Her turu ekrana yazdırıyoruz.
	for _, tour := range tours {
		//* Price alanı (string) olduğu için big.Float'a dönüştürüyoruz. 10 → taban (decimal)
		//* 10 → taban (decimal), 2 → precision, big.ToZero → yuvarlama yöntemi
		price, _, _ := big.ParseFloat(tour.Price, 10, 2, big.ToZero)
		fmt.Printf("%v ($%.2f)\n", tour.Name, price) // Fiyatı 2 decimal formatında yazdık.
	}

}

// * HATA KONTROLÜ TEK BİR NOKTADAN(FUNC) YAPILIR, HATA VARSA PROGRAM DURDURULUR.
func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

func contentFromServer(url string) string {
	resp, err := http.Get(url) // URL'e bir http.Get isteği gönderiyoruz.
	checkError(err)
	defer resp.Body.Close() // Func. bittiği gibi "response body" kapanır.

	bytes, err := ioutil.ReadAll(resp.Body) // body'yi byte olarak okuyoruz.
	checkError(err)
	return string(bytes) // string olarak dönüyoruz.
}

// * JSON içeriğini "[]Tour" STRUCTINA DÖNÜŞTÜRMEK.
func toursFromJSON(content string) []Tour {

	tours := make([]Tour, 0, 20) // Başlangıçta 20 kapasiteli bir slice.

	decoder := json.NewDecoder(strings.NewReader(content)) // ? JSON decoder oluşturuluyor; içerik string olduğu için "newReader" kullanıyoruz.

	_, err := decoder.Token() // ? İlk JSON token'ı okunur.
	checkError(err)

	var tour Tour

	//* Array bitene kadar döngü devam eder.
	for decoder.More() {

		// JSON objesini tour structına dönüştürme. (&&&&&&&&&&&&&&&&&&&&&&)
		err := decoder.Decode(&tour)
		checkError(err)
		tours = append(tours, tour) // slice'a ekle.
	}

	return tours
}
