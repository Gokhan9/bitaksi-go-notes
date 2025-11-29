package main

import (
	"fmt"
	"strings"
)

func main() {

	// Bir String tanımlanıyor (Tipi Otomatik Belirlenir → String)
	str1 := "An implicitly typed string."
	fmt.Printf("str1: %v:%T\n", str1, str1)
	// %v → değeri yazdırır
	// %T → değişkenin tipini yazdırır

	// Açıkça string olarak tanımlanan bir metin
	str2 := "An explicitiy typed string"
	fmt.Printf("str: %v:%T\n", str2, str2)

	// -------- String fonksiyonları --------

	// Tüm harfleri büyük yapar
	fmt.Println(strings.ToUpper(str1))

	// Baş harfleri büyük yapar. (Title Case)
	fmt.Println(strings.Title(str1))

	// -------- Karşılaştırmalar --------

	lValue := "hello"
	uValue := "hello"

	// harf farkı gözeten karşılaştırma
	fmt.Println("Equal?", (lValue == uValue)) //true

	// harf farkı gözetmeyen karşılaştırma
	fmt.Println("Equal non-case-sensitive?", strings.EqualFold(lValue, uValue)) // EqualFold → "Hello" ile "hello" eşit kabul eder
	// EqualFold → "Hello" ile "hello" eşit kabul eder

	// -------- İçerik arama (contains) --------

	fmt.Println("Contains exp?", strings.Contains(str1, "exp")) // str1 içerisinde "exp" var mı?

	fmt.Println("Contains exp?", strings.Contains(str2, "exp")) // str2 içerisinde "exp" var mı?

	// -------- Formatlı yazdırma ve repeat --------

	snow := "blue"

	//HATALI Kullanım: Println formatlama yapmaz!
	//Bu satır aslında '%s' görüp string yerine düz yazdırır.
	fmt.Printf("Mary had a little lamb.\nIts fleece as white as %s\n", snow)

	// Bir string'i tekrarlama
	fmt.Println(strings.Repeat(".", 10))
}

/*
	%v:%T ile değişken hem değeriyle hem tipiyle gösteriliyor.
	strings.ToUpper() → metnin tüm harflerini büyütür.
	strings.Title() → her kelimenin ilk harfini büyütür.

	== → normal karşılaştırma (case-sensitive)
	strings.EqualFold() → büyük-küçük harf farkını dikkate almaz.

	strings.Contains() → belirli bir alt metin var mı kontrol eder.

	strings.Repeat(".", 10) → ".........." üretir.
*/


