package main

import "fmt"

/*
Range’i KULLANMA NEDENLERİ

Dizi, slice, map ve string gibi yapılar üzerinde kolayca gezinmek.
Index ve değeri aynı anda almak (ör: for i, v := range slice).
Kodun daha okunabilir ve temiz olması.
Map üzerinde dolaşırken otomatik olarak key/value değerlerine erişmek.
Hata riskini azaltmak (manuel index yönetimi gerekmez).
*/

// SLICE
// Bir dilim (slice) tanımlıyoruz. 2'nin kuvvetlerini içeriyor.
var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

func main() {

	// range ile slice(pow) üzerinde döner.
	// i: index(0,1,2,..), v: index değeri (1,2,4,8)
	// Her adımda 2**1 = v yazdırılır.
	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}

	// 4 Elemanlı sabit uzunlukta string bir dizi tanımlanıyor.
	// range sadece index döndürüyor, değer direkt alınmak istenirse a[i] kullanılır.
	// i sırasıyla 0,1,2,3 olur.
	a := [...]string{"a", "b", "c", "d"}
	for i := range a {
		fmt.Println("array item", i, "its", a[i])
	}

	// sadece key değerini yazdırdık.
	// capitals1 adında bir map tanımlandı
	// range sadece key(anahtar) değerlerini döndürür. (VALUE için bir işlem)
	// key değişkeni map'in anahtarlarını sırayla alır.
	// capital1[key] değeri o anahtara karşılık gelen değeri verir.
	capitals1 := map[string]string{"Turkey": "İstanbul", "France": "Paris", "Japan": "Tokyo"}
	for key := range capitals1 {
		fmt.Println("Map item: Capital of", key, "is", capitals1[key])
	}

	//key, value değerlerini yazdıracağız.
	//key2:anahtar, value:değer - ikiside map'ten çekilir.
	capitals2 := map[string]string{"Turkey": "İstanbul", "France": "Paris", "Japan": "Tokyo"}
	for key2, val := range capitals2 {
		fmt.Println("Map item: capital of", key2, "is", val)
	}

	// capital3 adında bir map tanımlandı ve bunu key değeri ile mapleyeceğiz.
	// range bize sadece key anahtar değerini döner, value değerini istemedik.
	// capital3[key] değeri o anahtara karşılık gelen değeri vericek
	capital3 := map[string]string{"Turkey": "İstanbul", "Germany": "Berlin", "ABD": "Washington"}
	for key := range capital3 {
		fmt.Println("Map item: Capital Of", key, "is", capital3[key])
	}

	capitals4 := map[string]string{"Turkey": "İstanbul", "Japan": "Tokyo"}
	for k := range capitals4 {
		fmt.Println("Map Item: Capital Of", k, "is", capitals4[k])
	}
	capitals5 := map[string]string{"Turkey": "Ankara", "Spain": "Madrid"}
	for key3, value := range capitals5 {
		fmt.Println("Map Item: Capital Of", key3, "is", value)
	}

}
