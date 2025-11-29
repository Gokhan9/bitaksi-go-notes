package main

import (
	"fmt"
	"sort"
)

/*

Pointer → Gerçek verilerin tutulduğu bir array’e işaret eder
Length → Slice'da şu an kaç eleman var
Capacity → Pointer’ın işaret ettiği array’de en fazla kaç eleman sığabilir

*/

func main() {

	// Bir array oluşturuyoruz.
	myArray1 := [...]int{42, 27, 99}

	// Array’in tamamından bir slice oluşturuyoruz.
	// Burada mySlice1, myArray1'in underlying array’ini kullanır.
	mySlice1 := myArray1[:]
	fmt.Println(mySlice1)

	// Append : Colors
	// Bir slice oluşturuyoruz.
	var colors = []string{"red", "green", "blue"}
	fmt.Println(colors)

	// Slice’a yeni bir eleman ekliyoruz.
	// Eğer capacity yeterliyse aynı underlying array üzerinde kalır.
	colors = append(colors, "Purple")
	fmt.Println(colors)

	// colors[1:len(colors)] → Slice’ın 1. index’ten sona kadar olan kısmını alır.
	// Bu işlem slicing olduğu için yeni bir slice oluşturur
	// ama aynı underlying array’i paylaşır.
	colors = append(colors[1:len(colors)])
	fmt.Println(colors)

	// colors[:len(colors)-1] → Slice’ın son elemanını düşürür (truncate)
	colors = append(colors[:len(colors)-1])
	fmt.Println(colors)

	// make ile len=5, cap=5 olan bir slice oluşturuyoruz.
	numbers := make([]int, 5, 5)

	// Slice'ın elemanlarını manuel olarak dolduruyoruz.
	numbers[0] = 134
	numbers[1] = 72
	numbers[2] = 32
	numbers[3] = 12
	numbers[4] = 156
	fmt.Println(numbers)

	// Burada cap=5 ve len=5 olduğu için append yapmak
	// yeni bir underlying array oluşturur (çünkü capacity dolu).
	numbers = append(numbers, 235)
	fmt.Println(numbers)
	// Yeni kapasiteyi yazdırıyoruz.
	fmt.Println(cap(numbers))

	/// sort.Ints → slice içindeki integer'ları küçükten büyüğe sıralar.
	sort.Ints(numbers)
	fmt.Println(numbers)

	// appending
	myArray2 := [...]int{42, 27, 99}
	mySlice2 := myArray2[:]
	fmt.Println(mySlice2)

	mySlice2 = append(mySlice2, 100)
	fmt.Println(myArray2)

	// ----------------------------
	// make ile oluşturulan slice örnekleri
	// ----------------------------

	// x: len=3, cap=5
	x := make([]int, 3, 5)
	x[0] = 10
	x[1] = 20
	x[2] = 30
	fmt.Println(x)
	fmt.Println(len(x)) // length
	fmt.Println(cap(x)) // capacity

	// y: len=3, cap=3 (cap belirtilmedi, len kadar oluşturuldu)
	y := make([]int, 3)
	y[0] = 10
	y[1] = 20
	y[2] = 30
	fmt.Println(y)
	fmt.Println(len(y))
	fmt.Println(cap(y))

	// len - 3 | cap - belirtilmedi.
	l := make([]int, 3)
	l[0] = 1
	l[1] = 2
	l[2] = 3
	fmt.Println(l)
	fmt.Println(len(l))
	fmt.Println(cap(l))

	// z: literal slice → length kadar capacity oluşturur
	z := []int{10, 20, 30}
	fmt.Println(len(z))
	fmt.Println(cap(z))

	// literal slice - lenght kadar capacity
	k := []int{5,10,15}
	fmt.Println(len(k))
	fmt.Println(cap(k))

	// z1: indeks atamalı slice literal
	// 0:10, 2:30 → en büyük index 2 olduğu için len = 3
	z1 := []int{0: 10, 2: 30}
	fmt.Println(len(z1))
	fmt.Println(cap(z1))

	// x1 ve y1 örneği
	x1 := []int{10, 20, 30}
	// Append ile 40 ve 50 ekleniyor
	// Eğer capacity dolarsa y1 yeni bir underlying array alır
	y1 := append(x1, 40, 50)
	// x1 aynı kalır, y1 genişlemiş hâlidir
	fmt.Println(x1, y1)

	// ----------------------------
	// cars slice
	// ----------------------------

	//carslice
	carsSlice := []string{"Toyota", "Ford", "Nissan"}
	fmt.Println(carsSlice[2]) // Index 2 → Nissan

	// Append ile Tesla eklenir
	carsSlice = append(carsSlice, "Tesla")
	fmt.Println("CarsSlice len = ", len(carsSlice))
}
