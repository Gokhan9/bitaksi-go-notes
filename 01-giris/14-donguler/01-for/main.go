package main

import "fmt"

/*
For DÖNGÜSÜ KULLANMA NEDENLERİ

Tekrarlayan işlemleri otomatik yapmak (örn: 1’den 100’e kadar saymak).
Koşula bağlı döngüler oluşturmak (bir şart sağlanana kadar çalıştırmak).
Kodun akışını kontrol etmek ve belirli işlemleri belli sayıda yürütmek.
Performanslı ve basit bir döngü mekanizması sunması (Go’da tek döngü tipi for’dur).
*/

func main() {

	// i < 5 -> döngüde ki i'nin koşul kısmıdır.
	// i değeri 0, i == 5 olana kadar 1 arttırarak devam et, her turda i bir artar ve 5 olunca println değerini yaz.
	// 0,1,2,3,4 değerleri ekrana yazdırılır.
	for i := 0; i < 5; i++ {
		fmt.Println("value of is now:", i)
	}

	// bu bir sonsuz döngüdür, çünkü koşul kısmı boştur.(her koşulda true kabul edilir.)
	// sadece i++ olduğu için i sürekli artar, sonsuz döngüye girer.
	// yanlış kullanımdır.
	for i := 0; ; i++ {
		fmt.Println("value of is now:", i)
	}

	// x başlangıçta boş bir stringtir.
	// x "xxxx" olana kadar döngü çalışır. Her adımda x'e bir "x" eklenir.
	// Sırasıyla "", "x", "xx", "xxx" ve x = "xxxx" olunca döngü biter.
	x := ""
	for x != "xxxx" {
		fmt.Println("x'in değeri:", x)
		x = x + "x"
	}

	// Kullanılan bir yapı
	// Çoklu değişken kullanılan bir for döngüsü.
	// i = 0, j = 5 ve s = "a" olarak başlar.
	// Koşullar: i < 3 && j < 100 && s != "aaaaa"
	// Her turda: i++, j++, s = s + "a"
	// i: 0,1,2; j: 5,6,7; s: "a","aa","aaa", şeklinde ilerler.
	// Koşullardan biri bozulana kadar değer yazdırılır.
	for i, j, s := 0, 5, "a"; i < 3 && j < 100 && s != "aaaaa"; i, j, s = i+1, j+1, s+"a" {
		fmt.Println("value of i, j, s:", i, j, s)
	}

	// ÇOK KULLANMAYACAĞIZ-ESKİ BİR YAPI
	/* 	sum := 1
		fmt.Println("Sum:", sum)


		colors := string[]{"red", "green", "blue"}
		fmt.Println(colors)

		sum = 0
		for i := 0; i <10; i++ {
			sum += 1
		}
		fmt.Println("sum:", sum)

		for i := 0; i < len(colors); i++ {
			fmt.Println(colors[i])
		}

		for i := range colors {
			fmt.Println(colors[i])
		}

		sum = 1
		for sum < 1000 {
			sum += sum
			fmt.Println("Sum:", sum)
			if sum > 200 {
				goto endofprogram
			}
			if sum > 500 {
				break
			}
		}

	endofprogram:
	fmt.Println("end of program")
	*/
}

// -------------------------------------------- TUTORIAL POINT NOTLARI --------------------------------------------------
/*
ÇOKLU FOR DÖNGÜSÜ
*/
func main1() {

	var b int = 15                // 15
	var a int                     // 0
	numbers := [6]int{1, 2, 3, 5} //6 Eleman fakat 4 adet atanmış, geriye kalan 2 eleman 0 olur. {1, 2, 3, 5, 0, 0}

	/* for loop execution */
	/*

		a := 0 → döngü içinde yeni bir yerel a oluşturur. (Dıştaki a ile bağlantılı değildir.)
		a < 10 → 0'dan 9'a kadar döner
		a++ → her turda 1 artırır.
		NOT: Bu döngü bittikten sonra dıştaki a hâlâ 0’dır, çünkü içeridekisi başka bir değişkendir.
	*/
	for a := 0; a < 10; a++ {
		fmt.Printf("value of a: %d\n", a)
	}
	/*
		Burada kullanılan a, dışarıdaki global a’dır ve değeri 0’dır.
		b = 15 olduğu için döngü 0’dan 15’e kadar gider.
	*/
	for a < b {
		a++
		fmt.Printf("value of a: %d\n", a)
	}

	/*
		i → index (0,1,2,3,4,5)
		x → dizinin elemanı [1, 2, 3, 5, 0, 0]
	*/
	for i, x := range numbers {
		fmt.Printf("value of x = %d at %d\n", x, i)
	}
}

/*
DİZE İLE FOR DÖNGÜSÜ
Dize işlemleri için for döngüsünü kullanabilirsiniz.
Dize içeren for döngüsü, dizenin karakterleri üzerinde yineleme yapmak için kullanışlıdır.
*/
func main2() {

	str := "TutorialsPoint" //string değişken

	// Loop through the string by index
	/*
		i := 0 → index 0’dan başlar.
		i < len(str) → string uzunluğu kadar döner. ÖRN: TutorialsPoint 15 karakterse, döngü 0-14 arası döner.
		i++ index'i her tur 1 arttırır.
	*/
	fmt.Println("Characters of the string with their index:")

	for i := 0; i < len(str); i++ {
		fmt.Printf("[%2d]: %c\n", i, str[i]) // %2d → index değerini 2 karakterlik alan içine yaz. %c → sayıyı ASCII/UTF-8 karakteri olarak yazdır. str[i] → string içinde ki i'inci karakterin byte değeri.
	}
}

/*
SONSUZ DÖNGÜ OLARAK FOR DÖNGÜSÜ
Koşulu atlayarak sonsuz döngü içine sokabiliriz. Sonsuza kadar çalıştırmak istediğimiz içerik kısmını döngü gövdesinde tutun.
*/
func main3() {
	for {
		fmt.Println("hello world")
	}
}

/*
İÇ İÇE FOR DÖNGÜSÜ
*/

func main4() {
	//outer loop
	for i := 1; i <= 5; i++ { // Bu dış döngü her satırı temsil eder. i 1’den 5’e kadar gider. Yani toplamda 5 satır yazılacak.
		//inner loop
		for j := 1; j <= i; j++ { // "j" her satırda kaç yıldız yazılacağını belirler.
			fmt.Print("*")
		}
		fmt.Println() // prints a new line
	}
}

/*
i(satır)	j (yıldız sayısı)	Çıktı
1					1			  *
2					2			  **
3					3			  ***
4					4			  ****
5					5			  *****
*/

/*
Örnek
Aşağıdaki program, 2'den 100'e kadar asal sayıları bulmak için iç içe geçmiş bir for döngüsü kullanır
*/
func main5() {

	//local variable definition
	var i, j int

	for i = 2; i < 100; i++ { //Her sayı bir asal mı kontrol edilecek.
		for j = 2; j <= (i / j); j++ { // j <= i/j şartı, aslında j ≤ √i anlamına gelir.
			if i%j == 0 { // Eğer i, j’ye tam bölünüyorsa → sayı asal değildir
				break
			}
		}
		//döngü break ile kırılmadıysa, i sayısını bölecek j bulamadı. YANİ SAYILAR ASAL.
		if j > (i / j) {
			fmt.Printf("%d is prime\n", i)
		}
	}
}

/*
break
İç içe döngüler kullanıyorsanız, break ifadesi en içteki döngünün yürütülmesini durduracak ve bloktan sonraki kod satırını yürütmeye başlayacaktır.
*/

func main6() {

	var a int = 10

	for a < 20 { // a 20’den küçük olduğu sürece döngü devam eder.
		fmt.Printf("Value of a: %d\n", a)

		a++ // her döngüde arttır

		if a > 15 { // a değeri 16 olmadan döngü burada kırılır.
			break
		}
	}
}

/*
continue
Bir continue ifadesi , döngünün sonlandırılmasını zorlamak yerine , döngünün bir sonraki yinelemesini zorlar ve aradaki tüm kodları atlar.
*/

func main7() {

	var a int = 10

	for a < 20 { // a 20'den küçük olduğu sürece döngü çalışır.
		if a == 15 { //Special Case: "a" 15 olursa, "a" 1 arttırılır 16 olur continue ile döngü devam eder
			a = a + 1
			continue
		}
		fmt.Printf("value of a: %d\n", a)
		a++
	}
}

/*
GOTO
Go programlama dilinde goto ifadesi , aynı fonksiyondaki goto ifadesinden etiketli bir ifadeye koşulsuz geçiş sağlar.
Not : Herhangi bir programlama dilinde goto ifadesinin kullanılması kesinlikle önerilmez çünkü bu, bir programın kontrol akışını izlemeyi zorlaştırır ve programın anlaşılmasını ve değiştirilmesini zorlaştırır.
*/

func main8() {

	var a int = 10

	/* do loop variable */

LOOP:
	for a < 20 {
		if a == 15 { // Eğer a 15 olursa, a bir arttırılır ve 16 olur. "goto LOOP" → döngü başa döner. Böylece tamamen döngü atlanır, ekrana yazılmaz. NOT:Bu mekanizma, önceki continue örneğinin goto ile yapılmış hâlidir.
			a = a + 1
			goto LOOP
		}
		fmt.Printf("value of a: %d\n")
		a++
	}
}
