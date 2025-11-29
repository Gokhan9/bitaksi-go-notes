package main

/*

Fonksiyon, birlikte bir görevi gerçekleştiren bir grup ifadedir. Her Go programının en az bir fonksiyonu vardır: main() . Kodunuzu ayrı fonksiyonlara bölebilirsiniz.
Kodunuzu farklı fonksiyonlar arasında nasıl böleceğiniz size kalmış, ancak mantıksal olarak, her fonksiyon belirli bir görevi gerçekleştirecek şekilde bölünmelidir.
Bir fonksiyon bildirimi, derleyiciye bir fonksiyon adı, dönüş türü ve parametreler hakkında bilgi verir. Bir fonksiyon tanımı ise fonksiyonun gerçek gövdesini sağlar.

NOT : Fonksiyonlar aynı zamanda metot, alt rutin veya prosedür olarak da bilinir .

FONKSİYONLAR HAKKINDA
- Bir fonksiyon, kodu yeniden kullanılabilir bir birimde gruplandırmanıza olanak tanır.
- "func" Anahtar kelime, Fonksiyon Adı ve Köşeli Parantez içinde sıfır veya daha fazla parametre ve türden oluşan virgülle ayrılmış bir listeden oluşur.

FONKSİYON PARAMETRELERİ
- Tüm parametreler açıkça yazılmalıdır.
- Parametreler için herhangi bir tür çıkarımı yoktur.
- Parametreler için varsayılan değerler olmadığından, tüm fonksiyon parametreleri gereklidir.

FONKSİYON BİLEŞENLERİ
-Func − Bir fonksiyonun bildirimini başlatır.
-Fonksiyon Adı − Fonksiyonun gerçek adıdır. Fonksiyon adı ve parametre listesi birlikte fonksiyon imzasını oluşturur.
-Parametreler − Bir parametre, bir yer tutucu gibidir. Bir fonksiyon çağrıldığında, parametreye bir değer aktarırsınız. Bu değere gerçek parametre veya argüman denir. Parametre listesi, bir fonksiyonun parametrelerinin türünü, sırasını ve sayısını belirtir. Parametreler isteğe bağlıdır; yani, bir fonksiyon parametre içermeyebilir.
-Dönüş Türü − Bir fonksiyon bir değer listesi döndürebilir. return_types, fonksiyonun döndürdüğü değerlerin veri türlerinin listesidir. Bazı fonksiyonlar, istenen işlemleri değer döndürmeden gerçekleştirir. Bu durumda, return_type gerekli değildir.
-Fonksiyon Gövdesi − Fonksiyonun ne yaptığını tanımlayan ifadelerin bir koleksiyonunu içerir.
*/

import (
	"fmt"
	"math"
	"strings"
)

func main() {
	
}

// NO PARAMETERS
func SayHello1() {
	fmt.Println("hello")
	SayHello1()
}

func PrintHello() {
	fmt.Println("Hello")
	PrintHello()
}

// ONE PARAMETERS
func sayHello2(message string) {
	fmt.Println(message)
	message = "hello go"
}

func PrintHello1(name string) {
	fmt.Println("Hello" + name)
}

// Aynı tipteki parametreler birlikte bildirilebilir, ardından tek bir tip bildirimi yapılabilir.
func PrintGreetingName(greeting, name string) {
	fmt.Println(greeting + " " + name)

}

/*
RETURN
Fonksiyon parametrelerinin ardından, açıkça yazılması gereken sıfır veya daha fazla dönüş değeri(return_typesss) gelir.
Tek dönüş değerleri boş bırakılır, birden fazla dönüş değeri parantez içine alınır.
*Değerler, çağrı koduna "return" anahtar sözcüğü kullanılarak fonksiyonlardan döndürülür.
Bir fonksiyondan birden fazla değer döndürülecekse, bunlar virgülle ayrılır.
*/
func helloReturn(name string) string {
	return "Hello" + name
}

func HelloAndGoodbye(name string) (string, string) {
	return "Nasılsın" + name +  "Memnun oldum" + name
}

// Multiple parameters, multiple return values
func SumAndMultiply(a, b int) (int, int) {
	return a + b , a * b
}

/*
ADLANDIRILMIŞ DÖNÜŞ DEĞERLERİ VE ÇIPLAK DÖNÜŞ

Parametrelerin yanı sıra, dönüş değerleri isteğe bağlı olarak adlandırılabilir.
*Adlandırılmış dönüş değerleri kullanılırsa, "return" argüman içermeyen bir ifade bu değerleri döndürür.
*/
func SumAndMultiplyThenMinus(a, b, c int) (sum, mult int) {
	sum, mult = a + b , a * b
	sum -= c
	mult -= c
	return
}

/*
DEĞERLERE ve REFERANSLARA GEÇİŞ
*/
val := 2 // 2 olarak kalır, çünkü değerinin bir kopyası fonksiyona iletilmiştir.
func MultiplyByTwo(v int) int {
    v = v * 2
    return v
}
newVal := MultiplyByTwo(val) //4

/*
POINTER (işaretçiler)
Go'da tüm argümanlar değere göre iletilir, yani fonksiyona sağlanan değerin veya verinin bir kopyası oluşturulur.
*Ancak, bir fonksiyona iletilen verinin kopyasını oluşturmak İSTEMİYORSAK ve FONKSİYONDA Kİ verileri değiştirmek istiyorsak
"pointer" argümanını referans olarak kullanmalıyız.
*/

func HandlePointer(a, b *int) {
	
}

// 2 ADET ADD FONKSİYONU = OVERLOAD
func add(a, b int) int {
	// parametrenin veri tipi aynı ise sadece en sağdaki tipi bırakarak diğerleri kaldırılabilir.
	return a + b
}

func add(x, y int, z string) int {
	return x + y
}

// Gelen pointer'ın işaret ettiği string ekrana yazdırılır.
func sayHello(message *string) {
	println(*message)
}




// --------------------------------------------------------------- TUTORIAL POINT EXAMPLES -------------------------------------------------------------------------------------



func main1() {

	var a int = 100
	var b int = 200
	var ret int

	ret = max(a, b)

	fmt.Printf("max value is: %d\n", ret)

}

func max(sum1, sum2 int) int {

	var result int

	if (sum1 > sum2) {
		result = num1
	} else {
		result = num2
	}
	return result
}


/*
Örnek: Değere Göre Çağrı
*/

func updateValue(x int) {
    x = x * x
    fmt.Println("Inside updateValue Function, x =", x) // OUTPUT : 100
}

func main() {
    num := 10
    fmt.Println("Before function call, num =", num) // OUTPUT : 10

    // Call by value
    updateValue(num)

    fmt.Println("After function call, num =", num) // OUTPUT : 10
}

/*
*Örnek: Referansla Çağrı
*/

func updateValue(x *int) {
    *x = *x * *x
    fmt.Println("Inside updateValue Function, x =", *x) // OUTPUT : 100
}

func main() {
    num := 10
    fmt.Println("Before function call, num =", num) // OUTPUT : 10

    // Call by value
    updateValue(&num)

    fmt.Println("After function call, num =", num) // OUTPUT : 100
}

/*
Örnek: Değere Göre Çağrı
*/

func main() {
   /* local variable definition */
   var a int = 100
   var b int = 200

   fmt.Printf("Before swap, value of a : %d\n", a )
   fmt.Printf("Before swap, value of b : %d\n", b )

   /* calling a function to swap the values */
   swap(a, b)

   fmt.Printf("After swap, value of a : %d\n", a )
   fmt.Printf("After swap, value of b : %d\n", b )
}
func swap(x, y int) int {
   var temp int

   temp = x /* save the value of x */
   x = y    /* put y into x */
   y = temp /* put temp into y */

   return temp;
}

/*
Örnek: Yapılarla Değere Göre Çağrı
*/

// struct for student data
type Student struct {
    name  string
    age   int
    grade string
}

// Function to change the student data
func changeStudentData(s Student) {
    s.name = "Prakash Joshi"
    s.age = 21
    s.grade = "B"
    fmt.Println("Student Data Inside changeStudentData():\n", s) //2
}

func main() {
    student := Student{name: "Reese Witherspoon", age: 23, grade: "A"} // 1- student oluşturur ve ilk burayı çalıştırır aşağıdaki çıktıyı verir.
    fmt.Println("Student data before function call:\n", student)

    // Call by value
    changeStudentData(student) // main fonksiyonu içinde ki bu fonksiyonu çağırır ve changeStudentData fonksiyonu içinde ki print'i verir.

    fmt.Println("Student data after function call:\n", student)  // 3. 2 ile aynı sonucu döner.
}

/*
Örnek : Değer Olarak Fonksiyonlar
*/

func main() {
    /*declare a function variable*/
    getSquareRoot := func (x float64) float64 {
        return math.Sqrt(x)
    }
    /*use the function*/
    fmt.Println(getSquareRoot(9))
}

/*
Örnek: Bir Fonksiyonu Bir Değişkene Atama
*/

func addTwoNumbers(a int, b int) int {
    return a + b
}

func main() {

    /* assign the function to a variable */
    sum := addTwoNumbers()

    result := sum(100, 200)
    fmt.Println("Sum:", result)
}

/*
GO'DA BİR KAPATMA OLUŞTURMA
Creating a Closure in Go 

// Creation
counter := func() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
increment := counter()
*/

func main() {
    /*firstly, define an outer function*/
    updateCounter := func() func() int {
        // define a local variable inside the function
        count := 100
        return func() int {
            count++
            return count
        }
    }
    //now, creating a closure
    increment := updateCounter()

    fmt.Println(increment())
    fmt.Println(increment())
}

/*
Değerleri Kapanışlara Aktarma
*/

func main() {
    updateCounter1 := func (initial int) func() int {
        count := initial
        return func() int {
            count++
            return count
        }
    }
    // Create a closure with an initial value
    inc_x := updateCounter1(100)

    fmt.Println(inc_x()) // OUTPUT: 101
    fmt.Println(inc_x()) // OUTPUT: 102

    // Create another closure with an initial value
    inc_x = updateCounter1(200)

    fmt.Println(inc_x()) // OUTPUT: 201
    fmt.Println(inc_x()) // OUTPUT: 202
}


/*
*Bir Yöntemin Sözdizimi

func (variable_name variable_data_type) function_name() [return_type]{}
   /* function body
*/

// ! NOT: Interface, STRUCT'a benzer fakat Interface'ler "FONKSİYONLARIN" içerisinde kullanılıyor.

/* define a circle */
type Circle struct {
    x, y, radius float64
}
/* define a method for circle */
//*"receiver"
func (circle Circle) area() float64 {
    return math.Pi * circle.radius * circle.radius

}

func main() {

    circle := Circle{x: 0, y: 0, radius: 5}
    fmt.Printf("Circle Area: %f\n", circle.area())
}

/*
*Alıcı Yapı Türüne Sahip Yöntemler
*/

// Struct
type Rectangle struct {
    width, height, float64
}
// Define a method  with struct type "receiver"
//* "receiver"
func(rect Rectangle) Area() float64 {
    return rect.width * rect.height
}

func main() {
    rect1 := Rectangle{width: 2.4, height: 4.5}
    fmt.Printf("Area of rectangle", rect1.Area())
}

/*
Go - Anonymous function

-Go'da anonim fonksiyonlar (lambda fonksiyonları veya fonksiyon sabitleri olarak da bilinir), isimsiz olarak tanımlanan fonksiyonlardır. 
Bir fonksiyonu tekil olarak bildirmeden satır içi olarak tanımlamak istediğinizde bunları kullanabiliriz.

-Go'nun anonim işlevleri, geçici ve tek kullanımlık işlevleri tam olarak istediğiniz yerde, bir ad vermeden tanımlamanıza olanak tanır.

-Bu kullanışlı küçük işlevler, küçük mantık parçalarını aktarmanız gerektiğinde kodunuzu düzenli ve çok yönlü tutar.
Kullanımı kolay ve zorlu görevler için yeterince sağlam olan bu araçlar, Go geliştiricileri için vazgeçilmez bir araçtır.

ÖRNEK: İsimsiz bir fonksiyon tanımlayıp greet veya add gibi bir değişkene yerleştirebilirsiniz.
*/

func main() {
    greet := func() {
        fmt.Println("Tutorials Point")
    }
    greet() // Call the anonymous function

    // With parameters and return value
    add := func (a, b int) int {
        return a + b
    }

    sum := add(9,5)
    fmt.Println("Sum:", sum)
}

/*
Invoked Function Expressions - Çağrılan Fonksiyon İfadeleri

- Anonim ifadenin nasıl anında oluşturulup çalıştırılacağını gösterir. Fonksiyon tek adımda tanımlanır ve çağırılır. Fonksiyon gövdesinin
hemen ardından, anında çalışmasını sağlayan " () " göreceğiz.
*/

func main(){
    //without parameters
    func () {
        fmt.Println("Executed Immadiately")
    }()

    result := func (a, b int) int {

        return a * b
        
    }(6, 4)
    fmt.Println("Result:", result)

    func (name string) {
        fmt.Printf("Hello, %s!\n", name)
        fmt.Println("Welcome to go!")
    }("Gökhan")
        
    /* OUTPUT
    Executed immediately!
    Result: 24
    Hello, Gökhan
    Welcome to go!
    */
}

/*
Closures and Variable Capturing - Kapanışlar ve Değişken Yakalama
- Anonim fonksiyonlar, kapsayıcı kapsamlarındaki değişkenlere erişebilir ve kapanışlar oluşturabilir.
- Bu programda iki önemli kapatma örneğini gösteriyoruz: counter() kendi iç count durumunu korur ve artırır, multiplier() ise çağrılar arasında faktör değerini hatırlar.
*/

func main() {

    c := counter()  
    fmt.Println(c())
    fmt.Println(c())
    fmt.Println(c())

    double := multiplier(2)
    triple := multiplier(3)
    fmt.Println(double(6))
    fmt.Println(triple(6))

}

func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

func multiplier(factor int) func(int) int {
    return func(i int) int {
        return x * factor
    }
}

/*
fetchData fonksiyonu sonuçları işlemek için bir geri çağırma fonksiyonunu kabul eder.
*/

package main
import (
   "fmt"
   "io" // io.ReadAll gibi I/O fonksiyonları için
   "net/http" // HTTP istekleri yapmak için
)
func main() {
    // fetchData fonksiyonunu çağırıyoruz. Bu fonksiyon URL'e HTTP isteği yapacak ve sonuçla callback'i çalıştıracak.
   fetchData("https://example.com", func(data []byte, err error) {
      if err != nil {
         fmt.Println("Error:", err) // Eğer hata varsa konsola yazdır ve fonksiyondan çık
         return
      }  
      fmt.Println("Data length:", len(data))// Hata yoksa gelen verinin uzunluğunu yazdır
   }) 
   // Wait for async operation
   fmt.Scanln() // Go rutin (goroutine) çalışırken programın hemen kapanmaması için kullanıcıdan bir giriş bekliyoruz. Böylece async işlem tamamlanana kadar program çalışmaya devam eder.
}
// fetchData fonksiyonu bir URL alır ve sonucu callback fonksiyonuna döner.
func fetchData(url string, callback func([]byte, error)) {
    // HTTP isteğini yeni bir goroutine içinde başlatıyoruz. Böylece fonksiyon bloklamadan çalışır (async davranış).
   go func() {
      resp, err := http.Get(url) // URL'e GET isteği gönderiyoruz.
      if err != nil {
         callback(nil, err) // Eğer hata varsa callback'e hatayı gönder
         return
      }
      defer resp.Body.Close() // İşimiz bitince HTTP bağlantısını kapat
      data, err := io.ReadAll(resp.Body) // Sunucudan gelen tüm veriyi oku
      callback(data, err) // Okunan veriyi ve varsa hatayı callback'e gönder
   }()
}


/*
Struct Fields with Function Types - Fonksiyon Türlerine Sahip Yapı Alanları

- "transform" ve "validate" dizeleri dönüştürme ve doğrulama işlemi için kullanılır.
*/

// Bu struct, 2 adet fonksiyon vardır. Processor, "string işleme yetenekleri olan bir obje" gibi düşünülebilir.
type Processor struct {
    transform func(string) string
    validate func(string) bool
}

func main() {
    /* Burada struct’ın içindeki fonksiyonlara anonim fonksiyonlar (lambda) atanıyor. */
    p := Processor{
        transform: func(s string) string {
            return strings.ToUpper(s)
        },
        validate: func(s string) bool {
            return len(s) > 0
        },

        fmt.Println(p.transform("hello")) // HELLO 
        fmt.Println(p.validate("")) // string boş == false döner
    }
}
