package main

import "fmt"

func main() {

	var i int // i adında bir int değişken tanımlanıyor; makina dilinde varsayılan değeri 0'dır. Go'da değişkenlere başlangıç değeri verilmezse, otomatik olarak "sıfır değeri" atanır

	fmt.Println(
		"address of i is:", &i, // &i → i değişkeninin bellekteki adresini verir (örneğin: 0xc000014080 gibi)
		"value at address is:", *(&i)) // *(&i) → i’nin adresindeki değeri okur; burada i=0 olduğu için sonuç 0’dır.

	x := 23

	fmt.Println(
		"address of x is:", &x, // &x → x’in bellekteki adresi
		"value at address is:", *(&x)) // *(&x) → x’in adresindeki değeri okur (yani 23)

	fmt.Println(*(&i))
}
