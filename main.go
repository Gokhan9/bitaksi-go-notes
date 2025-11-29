package main

import (
	config "bitaksi-go/config"
	entities "bitaksi-go/entities"
	models "bitaksi-go/models"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

// * go.mod oluşturmak gerekiyor burası için.
func main() {
	Demo1()
	Demo2()
	Demo3()
	Demo4()
	Demo5()
	Demo6()
}

// FINDALL
func Demo1() {
	//* DB bağlantısı almak için "config" paketindeki fonksiyon çağırılır.
	db, err := config.GetMySQLDB()
	if err != nil {
		fmt.Println("DB ERROR:", err) // ! Eğer bağlantı kurulamazsa hata ekrana yazılır ve fonksiyon durdurulur.
		return
	}

	// Declare and initialize productModel here
	//* ProductModel structı burada oluşturulur ve DB alanına alınan bağlantı atanıyor. "productModel" üzerinden CRUD fonksiyonları çağırılır.
	productModel := models.ProductModel{
		Db: db,
	}

	//* Tüm Productları getirmek için ProductModel içinde ki FindAll() fonksiyonu çağırılır.
	products, err2 := productModel.FindAll()
	if err2 != nil {
		fmt.Println(err2) // ! Sorgu sırasında hata varsa ekrana basar.
		return
	}

	fmt.Println("PRODUCT: ", len(products)) //* Gelen "PRODUCT" sayısı ekrana yazdırılır.
	//* "products" slice'ı üzerinde dönülerek her ürünün bilgisi ekrana yazdırılır.
	for _, product := range products {
		fmt.Println("ID: ", product.ID)
		fmt.Println("Name: ", product.Name)
		fmt.Println("Price: ", product.Price)
		fmt.Println("Quantity: ", product.Quantity)
		fmt.Println("Status: ", product.Status)
		fmt.Println("---------------")
	}
}

// STATUS
func Demo2() {

	//* Database bağlantısı almak için config içindeki function çağırılır.
	db, err := config.GetMySQLDB()
	if err != nil {
		fmt.Println("DATABASE ERR:", err) // ! Bağlantı kurulamazsa hatayı döner
	} else {
		productModel := models.ProductModel{ // * Hata yoksa "ProductModel" struct'ı burada oluşturulur ve DB alanına bağlantı atanır.
			Db: db,
		}

		//* Product'ları (true/false) durumuna göre getirir. Bu örnekte "true" aktif.
		products, err2 := productModel.FindByStatus(true)
		if err2 != nil {
			fmt.Println(err2) // ! Hata olursa ekrana yazdır.
		} else {
			fmt.Println("Products:", len(products)) // * Örneğe göre status'u true olan "PRODUCTLARIN" uzunluğunu verir.
			//* Dönen "PRODUCT" listesi üzerinden dönülerek her bir ürünün bilgisi yazdırılır.
			for _, product := range products {
				fmt.Println("ID: ", product.ID)
				fmt.Println("Name: ", product.Name)
				fmt.Println("Price: ", product.Price)
				fmt.Println("Quantity: ", product.Quantity)
				fmt.Println("Status: ", product.Status)
				fmt.Println("---------------")
			}
		}
	}
}

// FINDPRICEBETWEEN
func Demo3() {

	// * config dosyasında ki db bağlantımız için function çağırdık.
	db, err := config.GetMySQLDB()
	if err != nil {
		fmt.Println(err) // ! Bağlantı kurulamadığı durumda err döner
	} else {
		productModel := models.ProductModel{ // * else düşerse "ProductModel" structını burada kuruyor ve db bağlantısını kuruyoruz.
			Db: db,
		}
		// * 100-340 aralığında ki productsları getirir
		products, err2 := productModel.FindPriceBetween(100, 340)
		if err2 != nil {
			fmt.Println(err2) // ! Hata olursa ekrana bas
		} else {
			fmt.Println("Products", len(products)) // * Aralıkta ki ürünleri listeler.
			//* Dönen "PRODUCT" listesi üzerinden dönülerek ürün bilgilerini döner
			for _, product := range products {
				fmt.Println("ID: ", product.ID)
				fmt.Println("Name: ", product.Name)
				fmt.Println("Price: ", product.Price)
				fmt.Println("Quantity: ", product.Quantity)
				fmt.Println("Status: ", product.Status)
				fmt.Println("---------------")
			}
		}
	}
}

// INSERT - Dizine veri eklemek.
func Demo4() {

	db, err := config.GetMySQLDB()
	if err != nil {
		fmt.Println(err)
	} else {
		productModel := models.ProductModel{
			Db: db,
		}

		// * Database'e eklenecek bir product nesnesi oluşturulur.
		// ! Burada "ID" hariç tüm alanlar doldurulur. Çünkü "ID" veritabanında otomatik olarak üretilir. (AUTO_INCREMENT)
		product := entities.Product{
			Name:     "ABC",
			Price:    5.6,
			Quantity: 432,
			Status:   true,
		}

		//* "ProcutModel"de yer alan Create fonks. çağırılır ve product struct'ı pointer(&product) olarak seçilir. Neden Pointer? - Çünkü "create" fonks. product.ID'yi doldurur.
		err := productModel.Create(&product) // ?  Neden böyle yazdık? - (&product) - Çünkü "create" fonks. "product.ID, _ = result.LastInsertId()" şöyle bir satır vardı. Bu ID'nin çağıran fonksiyona geri dönebilmesi için "product pointer" kullanılmalı.
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("LAST ID:", product.ID) // * Ekleme başarılıysa DB'de oluşturulan otomatik "ID" yazdırılır. Bu "ID" değeri "Create" fonks. `LastInsertId()` doldurur.
		}
	}
}

// UPDATE
func Demo5() {

	db, err := config.GetMySQLDB()
	if err != nil {
		fmt.Println(err)
	} else {
		productModel := models.ProductModel{
			Db: db,
		}

		// * Güncellenmek istenen Product bilgisi oluşturulur.
		// ? "ID": Güncellenecek ürünün db'deki bensersiz kimliği
		// ? Diğer alanlar yeni değerlerdir.
		product := entities.Product{
			ID:       7,
			Name:     "xyz",
			Price:    6.7,
			Quantity: 324,
			Status:   true,
		}

		//* "UPDATE" fonks. çağırılır.  "rows" → Kaç satırın güncellendiğini döner..
		rows, err := productModel.Update(product)
		if err != nil {
			fmt.Println(err)
		} else {
			//* rows: "UPDATE" işleminden etkilenen satır sayısı. "1" ise güncelleme başarılı. "0" dönerse o ID'ye ait ürün yok.
			if rows > 0 {
				fmt.Println("DONE")
			}
		}
	}
}

// DELETE
func Demo6() {
	db, err := config.GetMySQLDB()
	if err != nil {
		fmt.Println(err)
	} else {
		productModel := models.ProductModel{
			Db: db,
		}

		//* "DELETE" fonks. çağırılır. Parametre olarak silinecek ürünün ID'si verilir. "rows" → Kaç satırın silindiğini döner..
		rows, err := productModel.Delete(11)
		if err != nil {
			fmt.Println(err)
		} else {
			// * rows sıfırdan büyükse(1) işlem başarılıdır.
			if rows > 0 {
				fmt.Println("Done")
			}
		}
	}
}
