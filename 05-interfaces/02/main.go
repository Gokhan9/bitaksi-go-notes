package main

import (
	"fmt"
	"strconv"
)

func main() {

	// Ferrari
	ferr := new(Ferrari)
	ferr.Brand = "Ferrari"
	ferr.Model = "F50"
	ferr.Color = "Red"
	ferr.Speed = 340
	ferr.Price = 1.4
	ferr.Special = true
	fmt.Println(ferr.Information())

	//Özel üretim bulunmayan marka örneği
	merc := new(Mercedes)
	merc.Brand = "Mercedes"
	merc.Model = "CLX"
	merc.Color = "Black"
	merc.Speed = 290
	merc.Price = 0.4
	fmt.Println(merc.Information())

	CarExecute(ferr)
	CarExecute(merc)

}

// Carface interface için tasarladığımız ve ortak kullanılan metot.
func CarExecute(c Carface) {

	fmt.Println("\n")
	fmt.Println("Araç Bilgisi: \n" + c.Information())
	fmt.Println("\n")

	msg := ""

	isRun := c.Run()
	if isRun {
		msg = " çalışıyor"
	} else {
		msg = " çalışmıyor"
	}
	fmt.Println("Araç" + msg + ".")

	isStop := c.Stop()
	if isStop {
		msg = " durdu"
	} else {
		msg = " fren boşaldı"
	}
	fmt.Println("Araç" + msg + ".")
}

type Carface interface {
	Run() bool
	Stop() bool
	Information() string
}

// STRUCTLAR

// BASE STRUCT
// Tüm OTOMOBİL STRUCTLARI
type Car struct {
	Brand string
	Model string
	Color string
	Speed int
	Price float64
}

// BASE STRUCT - FERRARI - LAMBORGHINI
type SpecialProduction struct {
	Special bool
}

//* Object Composition / Type Embeeding

// FERRARİ - START
type Ferrari struct {
	Car               //? Type Embeeding
	SpecialProduction //? Type Embeeding
}

func (_ Ferrari) Run() bool {
	return true
}

func (_ Ferrari) Stop() bool {
	return true
}

func (x *Ferrari) Information() string {
	ret := "\t" + x.Brand + " " + x.Model + "\n" + "\t" + "Color : " + x.Color + "\n" + "\t" +
		"Speed : " + strconv.Itoa(x.Speed) + "\n" + "\t" + "Price : " + strconv.FormatFloat(x.Price, 'g', -1, 64) + " Million"
	add := "Yes"
	if x.Special {
		ret += "\n" + "\t" + "Special: " + add
	}
	return ret
}

// FERRARİ - END

// LAMBORGHINI - START
type Lamborghini struct {
	Car               //? Type Embeeding
	SpecialProduction //? Type Embeeding
}

func (_ Lamborghini) Run() bool {
	return true
}

func (_ Lamborghini) Stop() bool {
	return true
}

func (x *Lamborghini) Information() string {
	ret := "\t" + x.Brand + " " + x.Model + "\n" + "\t" + "Color : " + x.Color + "\n" + "\t" +
		"Speed : " + strconv.Itoa(x.Speed) + "\n" + "\t" + "Price : " + strconv.FormatFloat(x.Price, 'g', -1, 64) + " Million"
	add := "Yes"
	if x.Special {
		ret += "\n" + "\t" + "Special : " + add
	}
	return ret
}

//LAMBORGHINI - END

// MERCEDES - START
type Mercedes struct {
	Car //* Type Embeeding
}

func (_ Mercedes) Run() bool {
	return true
}

func (_ Mercedes) Stop() bool {
	return true
}

func (x *Mercedes) Information() string {
	ret := "\t" + x.Brand + " " + x.Model + "\n" + "\t" + "Color : " + x.Color + "\n" + "\t" +
		"Speed : " + strconv.Itoa(x.Speed) + "\n" + "\t" + "Price : " + strconv.FormatFloat(x.Price, 'g', -1, 64) + " Million"

	return ret
}

// MERCEDES - END
