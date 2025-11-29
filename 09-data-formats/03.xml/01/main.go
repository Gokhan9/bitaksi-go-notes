package main

import (
	"encoding/json" // JSON formatına dönüştürmek için kullanılır
	"encoding/xml"  // XML verilerini okumak ve çözmek (unmarshal) için kullanılır
	"fmt"           // Ekrana çıktı yazdırmak için kullanılır
	"io/ioutil"     // Dosyadan tüm içeriği okumak için kullanılır
	"os"            // Dosya açma, oluşturma gibi işlemler için kullanılır
)

// * "XML" içindeki <person> elemanını temsil eden struct
// * Struct'ta ki tag'lar XML'de ki etikerlerle eşleşmesi için kullanılır.
type Person struct {
	XMLName   xml.Name `xml:"person"`    // XML'de ki <person> yapısını temsil eder.
	ID        int      `xml:"id"`        // <id> alanı
	FirstName string   `xml:"firstname"` // <firstname> alanı
	LastName  string   `xml:"lastname"`  // <lastname> alanı
	UserName  string   `xml:"username"`  // <username> alanı
}

// * XML dosyasındaki en dış eleman (<company>) için struct
// * İçinde birden fazla "person" olduğu için "[]slice" kullanıyo.
type Company struct {
	XMLName xml.Name `xml:"company"` //<company> kök etiketi
	Persons []Person `xml:"person"`  // İçindeki tüm <person> elemanlarını tutar
}

// Method of object person
// * Person objesi için ekrana yazdırmayı kolaylaştıran bir method. 	Sprintf ile özel format oluşturduk.
func (p Person) string() string {
	return fmt.Sprintf("\t ID : %d - Firstname : %s - Lastname : %s - Username : %s \n", p.ID, p.FirstName, p.LastName, p.UserName)
}

// * JSONDAN BİNARY'E DÖNÜŞTÜRMEK İÇİN ARA NESNE - XML TAGLARI YOKTUR, SADE YAPI SAĞLAR.
type jsonPerson struct {
	ID        int
	FirstName string
	LastName  string
	UserName  string
}

func main() {

	//* "Employees.xml" dosyasını okumak için açar
	xmlFile, err := os.Open("Employees.xml")
	if err != nil {
		fmt.Println("Opening File Error : ", err) // ! DOSYA AÇMA HATASI
		return                                    // ! PROGRAMDAN ÇIKAR
	}
	defer xmlFile.Close() // ! FONKSİYON BİTİNCE DOSYA OTOMATİK OLARAK KAPATILIR.

	xmlData, _ := ioutil.ReadAll(xmlFile) // * XML dosyasının tüm içeriğini []byte olarak okur.

	var c Company              // * XML verilerini "COMPANY" structına dönüştürmek için değişken.
	xml.Unmarshal(xmlData, &c) // * xmlData'yı "COMPANY" structına parse ediyoruz.

	//* write xml on screen
	fmt.Println(c.Persons)

	//* JSON’a dönüştürmeden önce geçici struct kullanılıyor
	var person jsonPerson
	var persons []jsonPerson

	//* XML'den gelen veriler jsonPerson struct'ına kopyalanıyor
	for _, value := range c.Persons {
		person.ID = value.ID
		person.FirstName = value.FirstName
		person.LastName = value.LastName
		person.UserName = value.UserName

		persons = append(persons, person) //* Slice içine ekliyoruz.

	}

	//* "persons" slice’ını([]jsonPerson) JSON formatına çevir
	jsonData, err := json.Marshal(persons)
	if err != nil {
		fmt.Println(err)
		os.Exit(1) //! JSON dönüşüm hatasında çık
	}

	//* Write JSON on Screen
	fmt.Println(string(jsonData))

	//* JSON verisini yazmak için "Employees.json" dosyası oluşturulur.
	jsonFile, err := os.Create("Employees.json")
	if err != nil {
		fmt.Println(err)
	}
	defer jsonFile.Close() //! Dosya otomatik kapanır

	jsonFile.Write(jsonData) //* JSON verilerini dosyaya yazar.
	jsonFile.Close()         //* Dosyayı kapatır (zaten defer var ama burada ekstra kapatılmış)
}
