package main

//* BASİT VERSİYON
import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {

	// istek atılacak URL
	url := "http://services.explorecalifornia.org/json/tours.php"

	// Belirtilen URL'e bir "get" isteği. -> http.Get bize bir *http.Response ve err döner.
	resp, err := http.Get(url)
	if err != nil {
		panic(err) // istek atılmazsa durur.
	}

	fmt.Printf("Response Type: %T\n", resp) //*http.Response tipinde bir struct döner.

	defer resp.Body.Close() //! Func. bitmeden önce "response" gövdesini kapatmak için defer kullanıyoruz. Ağ bağlantılarının sızmasını önlemek için.

	// * Response Body'i byte dizisi olarak okuyoruz.
	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	content := string(bytes) // string'e çeviriyoruz
	fmt.Println("Raw content:", content)
}
