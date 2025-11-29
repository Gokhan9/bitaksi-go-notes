package main

import (
	"fmt"
	"strconv" //STRING CONVERT
)

func main() {

	// ParseFloat: Bir string'i float64'e dönüştürür.
	// İkinci parametre olan 64 → kaç bit'lik bir float oluşturacağını söyler.(float64)
	f, _ := strconv.ParseFloat("1.234", 64)
	fmt.Println(f)

	// ParseInt: Bir string'i int64'e dönüştürür.
	// İlk parametre olarak "123" → parse edilecek string
	// İkinci parametre 0 → sayının tabanını (base) string'den otomatik çıkar (10'luk sistem)
	// Üçüncü parametre 64 → sonuç int64'e sığmalı.
	i, _ := strconv.ParseInt("123", 0, 64)
	fmt.Println(i)

	// ParseInt, hex(16'lık) formatı da tanır.
	// "0x1c8" → hex sayı
	//  0 base → Otomatik çöz, yani baştaki "0x" değerini görünce "hexadecimal" olduğunu anlar.
	d, _ := strconv.ParseInt("0x1c8", 0, 64)
	fmt.Println(d)

	// ParseUint: işaretsiz tamsayı (uint64) parse eder.
	// "789" değeri uint64'e çevirilir.
	u, _ := strconv.ParseUint("789", 0, 64)
	fmt.Println(u)

	// Atoi: string → int dönüşümü için kısa yol (base 10 sabittir.)
	// "135" → int değerine dönüştürülür.
	k, _ := strconv.Atoi("135")
	fmt.Println(k)

	// Hatalı bir string parse etmeye çalışınca hata döner.
	_, e := strconv.Atoi("wat")
	fmt.Println(e) //// strconv.Atoi: parsing "wat": invalid syntax
}
