package main

import "fmt"

func main() {

	//basic arrays
	// 3 ELEMANLI INTEGER BİR ARRAY. BAŞLANGIÇTA TÜM DEĞERLER 0
	scores := [3]int{}
	scores[0] = 34
	scores[1] = 87
	scores[2] = 91
	fmt.Println(scores)

	//examp.
	/* scores1 := [3]int{}
	scores1[0] = 3
	scores1[1] = 12
	scores1[2] = 23
	fmt.Println(scores1) */

	//renk dizisi
	// STRING TÜRÜNDE 3 ELEMANLI BİR ARRAY
	var colors [3]string
	colors[0] = "Red"
	colors[1] = "green"
	colors[2] = "blue"
	fmt.Println(colors)
	fmt.Println(colors[1])

	// renkler & sayılar
	var numbers = [5]int{5, 3, 1, 2, 4}
	fmt.Println(numbers)
	fmt.Println("Number of colors:", len(colors))   // colors array uzunluğu
	fmt.Println("number of numbers:", len(numbers)) // numbers array uzunluğu

	// array with automatic size
	// [...] kullanınca Go eleman sayısını otomatik belirler.
	myArray2 := [...]int{42, 27, 99}
	fmt.Println(myArray2)

	myArray3 := [...]int{42, 27, 99}
	fmt.Println(myArray3)

	//otomobiller
	var cars [3]string
	cars[0] = "tesla"
	cars[1] = "bmw"
	cars[2] = "lamborghini"
	fmt.Println(cars[1])
	fmt.Println("cars len : ", len(cars))

	//otomobiller
	cars2 := [3]string{"tesla", "bmw", "lamborghini"}
	fmt.Println(cars2[0])

	//Looping ranges
	var cars3 [3]string
	cars3[0] = "mercedes"
	cars3[1] = "tesla"
	cars3[2] = "jaguar"

	// i değişkeni 0'dan başlatılır.
	// i, cars3 dizisinin uzunluğundan küçük veya eşit olduğu sürece döngü devam eder.
	// Her iterasyonda cars3[i] değeri yazdırılır ve i bir artırılır.
	i := 0
	for i <= len(cars3)-1 {
		fmt.Println(cars3[i])
		i++
	}

	// j 0'dan başlar, j < len(cars3) olduğu sürece döngü sürer.
	// Her adımda j bir artar ve cars3[j] yazdırılır.
	for j := 0; j < len(cars3); j++ {
		fmt.Println(cars3[j])
	}

	// range ile hem index (key) hem value alma
	// range, dizinin her elemanı için index ve değer döndürür.
	// key = index, value = elemanın kendisi
	for key, value := range cars3 {
		fmt.Println("key=", key, "value=", value)
	}

	fmt.Println("\nrange loop ignore key or value")
	// range yine index ve value döndürür.
	for key, value := range cars3 {
		fmt.Println("key=", key, "&value=", value)
	}

	//index istemeyip, value değerleri isteyince yazılan for döngüsü
	//index istemediğimiz durumda "key" yerine _ yaparız.
	// _ kullanılmayan değerlere karşılık gelir.
	fmt.Println("\nrange loop ignore key or value")
	for _, value := range cars3 {
		fmt.Println("key=", "&value=", value)
	}

	// value istemeyip sadece index almak istediğimiz durumda value yerine _ koyarız.
	fmt.Println("\nrange loop ignore key or value")
	for key, _ := range cars3 {
		fmt.Println("key=", key, "&value=")
	}

}
