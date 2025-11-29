package main

/*
* - JSON(Javascript Object Notation) basit bir veri değişim biçimidir. Sözdizimsel olarak js'in nesne ve listelerine benzer. Genellikle web arka uçları ile tarayıcıda
*çalışan JS programları arasında iletişim için kullanılır.
* - Sunucu ve istemci arasında ki veri akışını sağlamak için kullanılır. İnsan tarafından okunması kolay, makine tarafından işlenmesi hızlıdır.
* - Go içinde JSON için "encoding/json" paketi kullanılır.
* - JSON paketi ile Go'da "JSON" verilerini okur ve yazarız.
* - Go'da encode yaparken "Marshal" veya "Encode" adlı fonksiyonlar kullanılır.
 */
import (
	"encoding/json" //* JSON verileri "encode/decode" için gerekli paket
	"fmt"
)

// ?Not1: Encode, bir veriyi belirli bir formata dönüştürmek / kodlamak demektir. "Örn: Bir struct’ı JSON string’e çevirmek"
// ?Not2: Decode, encode edilmiş bir veriyi asıl haline geri çevirmek / çözmek demektir. "Örn: JSON string → struct"

// * Employee adında bir struct. JSON verisinin Go tarafında ki karşılığıdır.
// * JSON verisi ile struct alanları isim olarak eşleştiği sürece "GO" bu yapıya "decode" işlemi için izin verir.
type Employee struct {
	ID                            int
	FirstName, LastName, JobTitle string
}

func main() {

	// * Örnek bir Employee struct.
	emp := Employee{
		ID:        425,
		FirstName: "Gökhan",
		LastName:  "cömert",
		JobTitle:  "developer",
	}

	//! ------------------------------------------
	// JSON ENCODE İŞLEMİ (Go → JSON)
	//! ------------------------------------------

	//* Employee struct'ını "JSON" formata çeviriyoruz.
	data, err := json.Marshal(emp)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	//* "[]byte" olarak dönen "JSON" verisini string'e çeviriyoruz
	jsonStr := string(data)
	fmt.Println("The json data is:")
	fmt.Println(jsonStr)

	//! ------------------------------------------
	// JSON DECODE İŞLEMİ (JSON → Go)
	//! ------------------------------------------

	//* "JSON" formatında bir byte dizisi.
	b := []byte(`{"ID":501,"FirstName":"Cihan","LastName":"Özhan","JobTitle":"Gopher"}`)
	var emp1 Employee

	//* "JSON" verisini Go struct'ına çevirme işlemi.
	err = json.Unmarshal(b, &emp1)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	fmt.Println("The employee value is:")
	fmt.Printf("ID : %d, Name:%s %s, JobTitle:%s", emp1.ID, emp1.FirstName, emp1.LastName, emp1.JobTitle)
}
