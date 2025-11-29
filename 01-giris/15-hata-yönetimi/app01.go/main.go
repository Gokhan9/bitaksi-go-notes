package main

import (
	"errors" //Hata (error) oluşturmak için kullanılır.
	"fmt"    //Ekrana yazdırma, formatlı çıktı alma
	"log"    //Loglama işlemleri için kullanılır.
	"os"     //İşletim sistemi ile etkileşim kurmaya yarar.
)

func main() {

	// f ve err adında 2 değişkenimiz var.
	// os.Open() belirtilen dosyayı açmaya çalışır.
	// Eğer dosya mevcutsa "f" değişkenine atanır. "err == nil"
	// Eğer dosya yoksa veya açılamıyorsa "f" nil olur ve err içinde hata bilgisi bulunur.
	// Böyle olası hatalardan garanti olarak korur ve programın çökmesini önleriz.
	f, err := os.Open("filename.ext")
	if err == nil {
		fmt.Println(f) // Dosya açılabildiyse dosya bilgisi yazdırılır.
	} else {
		fmt.Println(err.Error()) // Dosya yoksa veya açılamadıysa hata mesajı yazdırılır.
	}

	// errors.New() ile manuel olarak bir hata oluşturuyoruz.
	myError := errors.New("my error strings")
	fmt.Println(myError)

	// Bir fonksiyon veya metodun error döndürebileceğini göstermek için örnek kullanım.
	// i değerinin negatif olması bir "HATA DURUMU OLARAK KABUL EDİLİR."
	// fmt.Errorf() formatlı bir hata üretir. (string formatlama + hata oluşturma)
	// main(int, error) nesnesi dönerse kullanılabilir.
	i := -2
	if i < 0 {
		return 0, fmt.Errorf("Math: Hata mesajı %g", i)
	}

	//example
	/* 	attendanceEx := map[string]bool{
	   		"Gökhan": true,
	   		"Gizem":  true}
	   	attended, ok := attendanceEx["G"]
	   	if ok {
	   		fmt.Println("Gökhan attended?", attended)
	   	} else {
	   		fmt.Println("no info for gizem")
	   	} */

	// Bir map içerisinde değer arıyoruz.
	attendance := map[string]bool{
		"Ann":  true,
		"Mike": true}

	// ok = true'ya tekabül eder.
	// Map içinde "M" anahtarı aranıyor.
	// attended -> value, ok -> bu key var mı? (true/false)
	attended, ok := attendance["M"]
	if ok {
		fmt.Println("Mike attended?", attended)
	} else {
		fmt.Println("no info for mike")
	}

	//ETPhoneHome fonksiyonu iki değer döner (r, response  -  e, err)
	response, err := ETPhoneHome("I can't fly this bike forever!")
	if err != nil {
		// handle the error, often:
		// Bu örnekte hata direkt return edilerek fonksiyon sonlandırılıyor.
		return err
	}
}

func ETPhoneHome(msg string) (string, error) {
	return "data", errors.New("business bir hata") // Her zaman bir hata döndüren örnek fonksiyon.
}

type error interface {
	Error() string // error interface’inin tek zorunlu metodu: Error()
}

// BURADA EKRANADA YAZDIRIYORUZ(fmt. - os.exit(1))
// Hata kontrol fonksiyonu – hata varsa ekrana yazdırır ve programı tamamen sonlandırır.
func checkError1(err error) {
	if err != nil {
		fmt.Println("error", err)
		os.Exit(1) // UYGULAMA CRASH EDİLİR.
	}
}

// SADECE LOGLUYORUZ(log.)
// Hata kontrol fonksiyonu – hata varsa log kaydı oluşturur ve programı durdurur.
func checkError2(err error) {
	if err != nil {
		log.Fatal("ERROR:", err) // Hata loglanır ve program sonlandırılır.
	}
}
