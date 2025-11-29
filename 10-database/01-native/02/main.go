package main

import (
	"database/sql" //* SQL veritabanı ile etkileşim kurmak için gerekli Go paketi
	"fmt"          // * Ekrana yazdırmak
	"log"          //* log işlemleri

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq" //* Postgre Driver'ı, Başında "_" olması, paketin init fonksiyonunu çalıştırılması ama doğrudan kod içinde kullanılmaması anlamına gelir. Yani sadece "PostgreSQL" desteği sağlanıyor.
)

// * Product Yapısı: Bir ürünün veritabanında ki alanlarını temsil eder. Veri modellerini temsil ediyoruz.
type Product struct {
	ID          int
	Title       string
	Description string
	Price       float32
}

// * "db" değişkeni global olarak tanımlanır. Bu, uygulama genelinde veritabanı bağlantısının kullanılmasını sağlar.
var db *sql.DB

func main() {

}

// TODO: "init" fonksiyonu, paket başlatıldığında otomatik olarak çalışır. "VERİTABANI BAĞLANTISI AÇILIR."
func init() {
	var err error
	db, err = sql.Open("postgres", "postgres://user:pass@localhost:5432/productstore?sslmode=disable") //* "sql.Open" ile PostgreSQL'e bağlanmak için driver ve bağlantı stringi veriyoruz.
	if err != nil {
		log.Fatal(err) //* Hatalı bağlantıda programı durdurur.
	}
}

// TODO: "createProduct" fonksiyonu, veritabanına yeni bir ürün ekler.
func createProduct(prd Product) {

	//* "db.Exec" fonks. ile SQL INSERT sorgusu (MYSQL'de) çalışır..
	result, err := db.Exec("INSERT INTO products(title, description, price) VALUES ($1, $2, $3)", prd.Title, prd.Description, prd.Price)
	if err != nil {
		log.Fatal(err)
	}

	lastInsertID, err := result.LastInsertId() //* "lastInsertID" , PostgreSQL'de genelde desteklenmez, "MySQL" gibi veritabanlarında kullanılır.
	rowsAffected, err := result.RowsAffected() //* Etkilenen satır sayısını verir.
	fmt.Printf("Product with id=%d created successfully (%d row affected)\n", lastInsertID, rowsAffected)
}

// TODO: "getProducts" veritabanında ki tüm ürünleri getirir.
func getProducts() {
	//* "db.Query" SQL SELECT sorgusu
	rows, err := db.Query("SELECT * FROM Products")
	if err != nil {
		if err == sql.ErrNoRows { //! EĞER KAYIT YOKSA HATAYI DÖNER.
			fmt.Println("No records found")
			return
		}
		log.Fatal(err) //* Diğer hatalar için programı durdur.
	}
	defer rows.Close() //* Fonks. sonunda satırları kapat.

	var products []*Product //* Ürünleri "SAKLAMAK" için slice.
	for rows.Next() {       //* Her satır için
		prd := &Product{}
		err := rows.Scan(&prd.ID, &prd.Title, &prd.Description, &prd.Price) //* Satırdan verileri al.
		if err != nil {
			log.Fatal(err)
		}
		products = append(products, prd) //* SLICE'a ekle
	}
	if err = rows.Err(); err != nil {
		log.Fatal(err)
	}

	//* Tüm ürünleri ekrana yazdır.
	for _, pr := range products {
		fmt.Printf("%s, %s, $%2.f\n", pr.Title, pr.Description, pr.Price)
	}
}

// "getProductById" fonksiyonu, ID'ye göre tek tek ürün getirir.
func getProductById(id int) {

	var Product string
	err := db.QueryRow("SELECT title FROM products WHERE id=$1", id).Scan(&Product)

	switch {
	case err == sql.ErrNoRows:
		log.Printf("No product with ID.") //* Kayıt yoksa mesaj göster.
	case err != nil:
		log.Fatal(err) //! Başka bir hata varsa programı durdur.
	default:
		fmt.Printf("Product is %s\n", Product) //* ürünü ekrana yazdır.
	}
}
