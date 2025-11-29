package main

// * TEXT DEĞİL HTML KULLAN
import (
	"bytes"
	"html/template"
	"io/ioutil"
	"net/http"
)

type Page struct {
	Title           string
	Author          string
	Header          string
	PageDescription string
	Content         string
	URI             string
}

func loadFile(fileName string) (string, error) {
	bytes, err := ioutil.ReadFile(fileName)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func handler(w http.ResponseWriter, r *http.Request) {

	// string birleştirme işlemi
	var builder bytes.Buffer
	builder.WriteString("KODLAB AŞAĞIDAKİ GİBİDİR\n")
	builder.WriteString("704 sayfa\n")
	builder.WriteString("ISBN : 8.32.6324.66.3\n")
	builder.WriteString("Fiyat: 37tl\n")
	builder.WriteString("Boyut: 15 x 21\n")
	builder.WriteString("2. baskı\n")

	uri := "www.cihanozhan.com/yazilimcilar-icin-ileri-seviye-t-sql-programlama-kitabı/"

	page := Page{
		Title:           "Kitap : İleri Seviye T-SQL Programlama",
		Author:          "Cihan ÖZHAN",
		Header:          "Yazılımcılar İçin İleri Seviye T-SQL Programlama",
		PageDescription: "Yazılımcılar İçin İleri Seviye T-SQL Programlama Kitabı",
		Content:         builder.String(),
		URI:             "http://" + uri}

	t, _ := template.ParseFiles("page.html")
	t.Execute(w, page)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":9000", nil)
}
