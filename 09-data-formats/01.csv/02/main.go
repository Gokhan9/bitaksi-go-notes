package main

import (
	"encoding/csv"
	"encoding/json" //JSON dönüştürme işlemleri için kullanılır
	"fmt"
	"os"      // Dosya işlemleri (açma, kapama, oluşturma) için kullanılır
	"strconv" // String → int dönüştürme işlemleri için kullanılır
)

type Employee struct {
	FirstName string // CSV'deki birinci sütun
	LastName  string // CSV'deki ikinci sütun
	Age       int    // CSV'deki üçüncü sütun (string → int dönüştürülecek)
}

func main() {

	//* "data.csv" dosyasını okumak için açıyoruz
	csvFile, err := os.Open("data.csv")
	if err != nil {
		fmt.Println(err) //! Dosya açılamazsa hatayı yaz
	}
	defer csvFile.Close() //! Fonksiyon bitince dosya otomatik kapanır

	//* Dosyayı satır satır okumak.
	reader := csv.NewReader(csvFile)

	//* FieldsPerRecord = -1 → CSV satırlarında farklı sayıda sütun olsa bile hata verme!
	reader.FieldsPerRecord = -1

	//* CSV'deki tüm satırları [][]string olarak oku
	csvData, err := reader.ReadAll()
	if err != nil {
		fmt.Println(err)
		os.Exit(1) //! Okuma hatasında programı sonlandır
	}

	var emp Employee         //* Tek bir Employee nesnesi
	var employees []Employee //* Tüm çalışanları tutacak slice

	//* CSV’den okunan her satır için
	for _, each := range csvData {
		emp.FirstName = each[0]            // 1. sütun → FirstName
		emp.LastName = each[1]             // 2. sütun → LastName
		emp.Age, _ = strconv.Atoi(each[2]) // 3. sütun string → int dönüşümü
		employees = append(employees, emp) // employees listesine ekle
	}

	// Convert to JSON
	//* employees slice’ını JSON formatına dönüştür
	jsonData, err := json.Marshal(employees)
	if err != nil {
		fmt.Println(err)
		os.Exit(1) //! json dönüştürmede hata olursa çık
	}

	fmt.Println(string(jsonData)) // JSON'u ekrana yaz

	//* yeni bir json dosyası oluştur.
	jsonFile, err := os.Create("data.json")
	if err != nil {
		fmt.Println(err)
	}
	defer jsonFile.Close() //! Fonksiyon bitince dosya otomatik kapanır.

	//* save JSON
	jsonFile.Write(jsonData)
	jsonFile.Close()
}
