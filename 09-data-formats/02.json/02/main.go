package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// name structu tanımlıyoruz
type Name struct {
	Family   string
	Personal string
}

// email structu tanımlıyoruz
type Email struct {
	ID      int
	Kind    string
	Address string
}

// Interest structu tanımlıyoruz
type Interest struct {
	ID   int
	Name string
}

// Person structu tanımlıyoruz
type Person struct {
	ID        int
	FirstName string
	LastName  string
	Username  string
	Gender    string
	Name      Name
	Email     []Email
	Interest  []Interest
}

// FONKSİYON TANIMLIYORUZ

// * Dışarıdan aldığı person nesne pointer'ını alıp geriye dönecek GetPerson metodu
func GetPerson(p *Person) string {
	return p.FirstName + " " + p.LastName
}

// * Dışarıdan aldığı Person nesne pointer'ını ve index bilgisini alıp geriye string olarak Email dönecek GerPersonEmailAddress metodu.
// * Geriye string döner
func GetPersonEmailAddress(p *Person, ind int) string {
	return p.Email[ind].Address
}

// * Dışarıdan aldığı Person nesne pointer'ını ve index bilgisini alıp geriye string olarak Email dönecek GetPersonEmail metodu.
// * Geriye Email struct tipinde nesne döner
func GetPersonEmail(p *Person, ind int) Email {
	return p.Email[ind]
}

func WriteMessage(msg string) {
	fmt.Println(msg)
}

func WriteStarLine() {
	fmt.Println("******************")
}

// * Oluşturulan Person nesnesini parametre olarak alır ve JSON olarak kaydedecek METOD
func SaveJSON(fileName string, key interface{}) {

	outFile, err := os.Create(fileName)
	checkError(err)
	encoder := json.NewEncoder(outFile)
	err = encoder.Encode(key)
	checkError(err)
	outFile.Close()
}

func checkError(err error) {
	if err != nil {
		fmt.Println("Fatal Error: ", err.Error())
		os.Exit(1)
	}
}

func main() {

	//*JSON işlemleri için oluşturulan struct yapısının nesnesinin üretilmesi.
	person := Person{
		ID:        7,
		FirstName: "Gökhan",
		LastName:  "cömert",
		Username:  "GökhanCömert",
		Gender:    "true",
		Name:      Name{Family: "dijibil", Personal: "Gökhan"},
		Email: []Email{
			Email{ID: 1, Kind: "WORK", Address: "gökhan@dijibil.com"},
			Email{ID: 2, Kind: "HOME", Address: "gökhancomert@gmail.com"},
		},
		Interest: []Interest{
			Interest{ID: 1, Name: "C#"},
			Interest{ID: 2, Name: "GO"},
			Interest{ID: 3, Name: "SQL Server"},
			Interest{ID: 4, Name: "Oracle"},
		},
	}

	WriteMessage("Reading Operation Started.")

	WriteMessage("Personal Fullname")
	WriteStarLine()
	res := GetPerson(&person)
	WriteMessage(res)
	WriteStarLine()

	WriteMessage("\n")

	WriteMessage("Personal Email With Index")
	WriteStarLine()
	resEmail := GetPersonEmailAddress(&person, 0)
	WriteMessage(resEmail)
	WriteStarLine()

	WriteMessage("\n")

	WriteMessage("Personal Email Object With Index")
	WriteStarLine()
	resEmail2 := GetPersonEmail(&person, 0)
	fmt.Println(resEmail2)
	WriteStarLine()

	WriteMessage("Reading Operation Ended.")

	WriteMessage("\n")

	WriteMessage("Writing Operation Started.")

	SaveJSON("person.json", person)

	WriteMessage("Writing operation ended.")
}
