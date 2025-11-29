package main

/*
	- Paket Nedir?

	-Bir araya toplanmış(bundled) fonksiyonlar topluluğudur. Farklı birçok nesneyi de kendi içerisinde barındırır.
	-Her Go programı paketlerden oluşur.
	-Programlar main paketinde çalışmaya başlar.

	- Faydaları Nelerdir?

	-Namespace, yani ilgili fonksiyonları kapsayan ortak isim uzayı sağlar ve proje ya da, sistemde ki diğer fonksiyonlara karışmamyı sağlar.
	-Kod organizasyonu sağlar.
	-Derleyiciyi hızlandırır.



*/

import (
	"fmt"       // içe aktarım
	"math/rand" // içe aktarım
	"strings"   // içe aktarım

	// NAMESPACE ISIMLENDIRME YAPISI
	// içe aktarım	- DEFAULT KULLANIM - PAKET ADI NE OLACAK/nasıl erişicez? = color.
	// içe aktarım - TAKMA İSİM OLARAK KULLANMAK İSTERSEN "log" gibi isimlendirmeler yapılabilir.
	. "github.com/fatih/color" // Bu şekilde import edersen paketin tüm dışa açık (exported) fonksiyonları doğrudan kullanılabilir olur. Yani color.Red() yerine - Red("test")
	_ "github.com/fatih/color" // Bu import türü “sadece paket çalışsın ama ismini kullanmayacağım” anlamına gelir.
	/*
		go get logging coding github.com/fatih/color
	*/)

func main() {

	//fmt
	fmt.Println("example app")

	// bu örnekte "fmt" ve "math/rand" paketlerinin yolunu içe aktararak ("import") kullanır.
	fmt.Println("my favourite number is", rand.Intn(10))

	// strings
	fmt.Println(strings.Contains("test", "es"))         // "test" içinde "es" geçiyor mu? → true
	fmt.Println(strings.Count("test", "t"))             // "test" içinde "t" kaç kez geçiyor? → 2
	fmt.Println(strings.HasPrefix("unit_test", "unit")) // "unit_test" metni "unit" ile başlıyor mu? → true
	fmt.Println(strings.HasSuffix("file.jpg", "jpg"))   // "file.jpg" metni "jpg" ile bitiyor mu? → true
	fmt.Println(strings.Index("test", "e"))             // "test" içinde "e" karakterinin pozisyonu → 1
}
