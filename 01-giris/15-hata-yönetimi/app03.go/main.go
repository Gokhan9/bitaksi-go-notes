package main

import (
	"errors"
	"fmt"
)

func main() {

	// Example1

	// Bu döngü 7 ve 42 değerleri üzerinde dolaşır.
	// demo1 fonksiyonundan dönen hata varsa yazdırılır, yoksa sonuç yazdırılır.
	for _, i := range []int{7, 42} {
		if r, e := demo1(i); e != nil {
			fmt.Println("demo1 failed: ", e) // e hata mesajını içerir.
		} else {
			fmt.Println("demo1 worked:", r) // r başarılı sonucu içerir.
		}
	}

	// Aynı işlem demo2 fonksiyonu için yapılır.
	// demo2 özel hata tipi (argError) kullanır.
	for _, i := range []int{7, 42} {
		if r, e := demo2(i); e != nil {
			fmt.Println("demo2 failed:", e)
		} else {
			fmt.Println("demo2 worked:", r)
		}
	}

	// demo2(42) çağrılır ve hata döneceği için e değişkeni error içerir.
	_, e := demo2(42)

	// Hatayı özel tür olan *argError'a cast etmeye(dönüştürmeye)çalışıyoruz.
	// Eğer hata gerçekten *argError türündeyse ok = true olur.
	if ae, ok := e.(*argError); ok {
		// Özel hata tipinin içindeki alanlara erişebiliriz.
		fmt.Println(ae.arg)  // Hatanın oluştuğu argüman
		fmt.Println(ae.prob) // Sorunun açıklaması
	}

}

// Example 1

// demo1 basit bir hata döndürme örneğidir.
func demo1(arg int) (int, error) {
	// Eğer arg 42 ise bu özel bir hata durumu olarak kabul edilir.
	if arg == 42 {
		// errors.New() ile string tabanlı hata döndürülür.
		return -1, errors.New("can't work with 42")
	}
	// Hata yoksa arg + 3 döndürülür ve hata nil olur.
	return arg + 3, nil
}

/* func demo5example(arg int) (int, error) {
	if arg == 42 {
		return -1, errors.New("cant work with 42")
	}

	return arg + 3, nil
} */

// Example 2

// Bu örnekte özel bir error tipi tanımlanır.
type argError struct {
	arg  int
	prob string
}

// Error() metodu argError'un error interface'ini implement etmesini sağlar.
// Yani argError artık bir error olarak davranabilir.
func (e *argError) Error() string {
	return fmt.Sprintf("%d - %s", e.arg, e.prob)
}

func demo2(arg int) (int, error) {
	// Eğer arg 42 ise bu sefer özel hata tipini döndürüyoruz.
	if arg == 42 {
		return -1, &argError{arg, "can't work with it"}
	}
	// Hata yoksa normal sonuç döner.
	return arg + 3, nil
}

/* func demo3example(arg int) (int, error) {
	if arg == 42 {
		return -1, &argError(arg, "cant work it")
	} else {
		return arg + 3, nil
	}
} */
