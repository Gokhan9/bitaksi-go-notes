package main

import (
	"fmt"
	"reflect"
)

/*
	Değişken tanımlama ve temel reflection
*/

var sayi = 13

const aciklama = "Ornek bir go uygulaması"

var a = "this is stored in the variable a" //global scope
var b, c = "stored in b", "stored in c"    //global scope
var d string

var (
	str2 = ""
	str3 = ""
)

//Fonksiyon alanının dışında, her yapı bir anahtar kelime(var, func vs.) ile başlar.
// ve := yapısını kullanmak mümkün değildir
// y := 7 // HATA!

func main() {

	x := 5

	/*
		using var
	*/

	var message string
	message = "Merhaba MARS!"
	fmt.Println(message)

	var var1 int
	var var2 int = 3
	var var3 float64

	var fullName string = "gökhan"
	fullName += "	/ CODER"
	fmt.Println(fullName)

	fmt.Printf("%v \n", a)
	fmt.Printf("%v \n", b)
	fmt.Printf("%v \n", c)
	fmt.Printf("%v \n", d)

	/*
		int, uint, byte, rune
	*/
	var var4 uint8 = 255
	var var5 byte = 255

	//uint16, uint32, uint64 şeklinde kullanımlar mevcut.

	// NOT : "u" ile başlayan veri tipleri birçok dilden bildiğimiz üzere unsigned(sinyalsiz)'dir.
	// yani 0'dan küçük-eksi değer alamaz.

	// Eksi değer alabilen veri tipleri ise aşağıdaki gibidir:
	// int8, int16, int32, int64 tipleri signed'dir. yani eksi değer alabilir.
	// float için ise: float32 ve float64 veri tipleri mevcuttur.

	//ek olarak rune tipi vardır.

	//var6 := 4
	//var var7 int32 := 3

	//mixed
	//var message = "hello world"
	//var a, b, c, d = 1, false, 3, 4

	/*
		Zero-Value Initialization - Go’da var ile değer verilmezse otomatik (implicit) zero-value initialization yapılır.
	*/
	var a int    //0
	var b string //""
	var c bool   //false
	var d []int  //nil

	/*
		ÖRTÜLÜ (Implicit)
		:= kısa değişken tanımlama
	*/
	x := 10 //Implicit Initialization (type inference) - Tür otomatik çıkarılır
	y := "merhaba"
	z := 3.14

	// "var" ama tür belirtmeden
	var x = 10
	var y = "test"

	/*
		BELİRGİN (Explicit)
		Fonksiyonların dışında bu şekilde kullanım yapılır.
	*/
	var x int = 10 //Explicit Initialization - Türü açıkça belirtilmiş
	var y string = "merhaba"
	var z float64 = 3.14

	/*
		Kısaltılmış değişken bildirimleri - IMPLICIT
		Sadece Fonksiyonların İçinde Geçerli
	*/
	u := 42
	v, n := "foo", true
	// you can only do this inside a func
	message := "hello world!"
	a, b, c := 1, false, 3
	d := 4
	e := true

	a := 10
	b := "golang"
	c := 4.17
	d := true
	e := "Merhaba"
	f := "Golang nasıl ama?" //back ticks work like double quotes
	g := "M"

	fmt.Printf("%v \n", a)
	fmt.Printf("%v \n", b)
	fmt.Printf("%v \n", c)
	fmt.Printf("%v \n", d)
	fmt.Printf("%v \n", e)
	fmt.Printf("%v \n", f)
	fmt.Printf("%v \n", g)

	/*
		reflect
	*/

	var var8 float64 = 5.4
	fmt.Println(var8)
	fmt.Println(reflect.TypeOf(var8)) // "reflect" import edilerek "TypeOf" metoduna eriştik ve verinin tipini elde ettik. Verilen değişkenin tipini string olarak döndürür.

	var var9 int = int(var8)          // int'e dönüşümünü tamamladık
	fmt.Println(reflect.TypeOf(var9)) // Dönüşüm sonrası verinin tipi "int"
	fmt.Println(var9)

	// Temel olarak bu kadar basit ve diğer tipler içinde aynı şekilde yapılabilir. byte() vb..

	// ---------------

	var myFloat32 float32 = 42.
	myComplex := complex(2, 3)

	println(myFloat32)
	println(myComplex)
	println(real(myComplex))
	println(imag(myComplex))

	//Adresini almak mümükü
	return &u

}
