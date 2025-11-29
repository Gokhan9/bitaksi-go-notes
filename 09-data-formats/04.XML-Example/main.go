package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
)

// * a structure representing the "employee" structure in xml
// Todo: the tags in the struct must match the tags in the xml file
type Employee struct {
	XMLName   xml.Name `xml:"employee"` // XML tag: <employee>
	ID        int      `xml:"id"`
	FirstName string   `xml:"firstname"`
	LastName  string   `xml:"lastname"`
}

// * "Employees" is the outermost element in the xml file. We are using "[]slice" because there is more than one "Employee" in it
type Employees struct {
	XMLName   xml.Name   `xml:"employees"`
	Employees []Employee `xml:"employee"`
}

// * takes a json string, unmarshals it into a generic map then convertt that map into xml output
func ConvertJSONToXML(jsonData []byte) ([]byte, error) {

	// json structure
	var data interface{}

	// parsing json into a empty interface
	err := json.Unmarshal(jsonData, &data)
	if err != nil {
		return nil, err
	}

	// convert to xml
	xmlOutput, err := xml.MarshalIndent(data, "", " ")
	if err != nil {
		return nil, err
	}
	return xmlOutput, nil

}

func main() {

	// emp struct
	employees := Employees{
		Employees: []Employee{
			{ID: 1, FirstName: "Gökhan", LastName: "CÖMERT"},
			{ID: 2, FirstName: "Ahmet", LastName: "ALA"},
		},
	}

	// convert to xml with xml.MarshalIndent
	xmlData, err := xml.MarshalIndent(employees, "", " ")
	if err != nil {
		fmt.Println("xml marshal err:", err)
		return
	}

	// * print xmlData after convert process
	fmt.Println("xml output:\n", string(xmlData))

	// * Create a xmlFile
	xmlFile, err := os.Create("data.xml")
	if err != nil {
		fmt.Println("File create err:", err)
		return
	}
	defer xmlFile.Close()

	// * write xmldata into the file.
	_, err = xmlFile.Write(xmlData)
	if err != nil {
		fmt.Println("write err", err)
	}

}
