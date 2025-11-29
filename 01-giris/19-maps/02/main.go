package main

import (
	"fmt"
	"sort" // Go’da sıralama işlemleri yapmak için kullanılır.
)
/*

1. Slice’ları sıralama

sort.Strings() → string slice sıralar
sort.Ints() → int slice sıralar
sort.Float64s() → floating point slice sıralar
*/


func main() {

	//1.
	// make(map[int]string) → int key, string value olan boş bir map oluşturur
	categories := make(map[int]string)
	categories[1] = "java"
	categories[3] = "python"
	categories[7] = "golang"
	fmt.Println(categories)
	fmt.Println(categories[7])

	//2
	// make(map[string]string) → string key, string value oluşturur.
	states := make(map[string]string)
	fmt.Println("BOŞ:", states)

	// Map'e eleman ekleme
	states["IST"] = "İstanbul"
	states["ANK"] = "Ankara"
	states["ANT"] = "Antalya"
	fmt.Println("DOLU:", states)

	// Map’ten değer alma
	antalya := states["ANT"]
	fmt.Println("SEÇİLİ ŞEHİR:", antalya)

	// delete(map, key) → ANK anahtarını siler
	delete(states, "ANK")
	fmt.Println(states)

	// Yeni eleman ekleme
	states["ERZ"] = "Erzurum"

	// Map üzerinde range ile dolaşma
	for key, value := range states {
		fmt.Printf("%v: %v\n", key, value)
	}

	// states map nesnesinin elemanı adadince kapasiteli bir key listesi oluşturur.
	keys := make([]string, len(states))
	i := 0
	// Map içindeki tüm key’leri slice içine doldurma
	for key := range states {
		keys[i] = key
		i++
	}

	/*
		Sorting MAP
		map'ler sıralı değildir, bu yüzden önce key'ler slice’a alınır
		sonra slice sıralanır, en sonunda sıralı şekilde erişilir.
	*/

	sort.Strings(keys) // Key listesini alfabetik olarak sıralar..

	fmt.Println("\nSıralı")
	for i := range keys {
		fmt.Println(states[keys[i]])
	}
}
