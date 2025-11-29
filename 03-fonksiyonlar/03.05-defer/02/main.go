package main

import "fmt"

/*
DEFER deyimi, kendisini çevreleyen fonksiyon dönene kadar fonksiyon çalışmasını erteler.

Ertelenmiş fonksiyon çağrısının argümanları anında değerlendirilir,
Fakat fonksiyon çağrısı kendisini çevreleyen fonksiyon dönmeden işleme sokulmaz
*/

var isConnected bool = false //isConnected değişkeni varsayılan olarak bağlı değil.

func main() {

	fmt.Printf("Connection open: %v\n", isConnected) // PROGRAM BAŞINDA BAĞLANTININ AÇIK OLUP OLMADIĞINI YAZAR (FALSE) #1

	databaseProcessing() // databaseProcessing() fonksiyonu çağırılır. #2

	fmt.Printf("Connection open: %v\n", isConnected) // FONKSİYON ÇALIŞTIKTAN SONRA BAĞLANTININ AÇIK OLUP OLMADIĞINI TEKRAR YAZAR.

}

func databaseProcessing() {

	connect()                           // connect() çağırılır, bağlantı açılır ve yazdırılır. #3
	fmt.Println("Deferring disconnect") // disconnect() fonksiyonunun daha sonra çalışacağını söyler. Fonksiyon bitmeden hemen önce. #4

	defer disconnect() // bu satır çalıştıktan sonra disconnect() çağrısı ertelenir. #5

	fmt.Printf("Connection open: %v\n", isConnected) // Bağlantı açık olduğu için şuan true yazar. #6
	fmt.Println("doing something")                   // Asıl yapılacak işlemlerin yapıldığı çıktı.
}

func connect() {
	isConnected = true // Bağlantıyı Açar.
	fmt.Println("connected to database")
}

func disconnect() {
	isConnected = false // Bağlantıyı Kapatır.
	fmt.Println("disconnected!")
}
