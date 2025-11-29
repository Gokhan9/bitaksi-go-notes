package main

import "fmt"

func main() {

	// divide fonksiyonu iki değer döner: sonuç(float64) ve hata(errror)
	// Burada 1.0 / 0.0 hesaplanmaya çalışıldığı için hata döner.
	result, err := divide(1.0, 0.0)

	// Eğer hata varsa buraya gireriz.
	if err != nil {
		//Hatanın türünü kontrol ettik.
		switch err.(type) {
		case *ErrZeroDivision: // Eğer hata *ErrZeroDivision türündeyse (yani sıfıra bölme hatası)
			fmt.Println(err.Error()) //buraya girer.
		default:
			fmt.Println("What the h* just happened?") //başka hata türüyse buraya girer.
		}
	}

	// result değeri yazdırılır.
	// Eğer hata oluştuysa result büyük ihtimalle 0.0 olacaktır.
	fmt.Println(result)
}

func divide(a, b float64) (float64, error) {

	// b sıfıra eşitse, bu matematiksel olarak geçersiz bir işlem.
	// Bu yüzden hata döndürüyoruz.
	if b == 0.0 {
		return 0.0, NewErrZeroDivision("Cannot divide by zero")
	}
	// Eğer b sıfır değilse normal bölme işlemini döndürürüz.
	return a / b, nil
}
