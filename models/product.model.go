package models

import (
	"database/sql"

	entities "bitaksi-go/entities"

	_ "github.com/go-sql-driver/mysql"
)

// TODO: ProductModel struct'ı, veritabanı bağlantısnı taşır. Böylece bu struct'a bağlı metodlar üzerinden de işlem yapılabilir.
type ProductModel struct {
	Db *sql.DB
}

// * Tüm Productları Getirir.
func (productModel ProductModel) FindAll() ([]entities.Product, error) {

	/*
		DB'den tüm ürünleri getiren "STORED PROCEDURE" çağrısı yapılır.
		Query fonks, SQL sorgusunu çalıştırır ve sonuçları "rows" değişkenine döner.
		Hata olursa err değişkeninde tutulur.
	*/
	rows, err := productModel.Db.Query("call spFindAll")
	if err != nil {
		return nil, err // ! Sorgu çalışmaz yada DB bağlantısı koparsa tetiklenir, hata döner ve product listesi "nil" olur.
	} else {
		products := []entities.Product{} //* Productları tutmak için boş bir slice
		//* rows.Next() ile bir sonraki satıra geçilir, satır okunduğu sürece devam eder, satır bitince döngü sonlanır.
		for rows.Next() {
			//* Taranan verileri "geçiçi olarak tutan değişkenler oluşturulur". "Bunlar DB tablosunda ki kolon tiplerine karşılık gelir."
			var id int64
			var name string
			var price float32
			var quantity int64
			var status bool

			//* rows.Scan() ile dönen satırdaki kolonlar sırayla bu değişkenlere doldurulur. Sıra, DB'de ki SELECT sırası ile aynı olmalıdır.
			err2 := rows.Scan(&id, &name, &price, &quantity, &status)
			if err2 != nil {
				return nil, err2 // ! Satır okunurken(tip uyumsuzluğu, okuma hatası oluşursa) nil slice ve err2 dön
			} else {
				product := entities.Product{id, name, price, quantity, status} //* Okunan değerler ile bir Product nesnesi oluşturulur.
				products = append(products, product)                           //* Oluşturulan ürün slice'a eklenir.
			}
		}
		return products, nil //* Döngü bittikten sonra ürünler başarıyla döndürülür.
	}
}

// * ID almalı ve tek bir product geri döner.
func (productModel ProductModel) Find(id int) (entities.Product, error) {

	/*
		Verilen ID'ye göre "product" tablosundan veri döner. "STORED PROCEDURE"
		Sorguda '?' "placeholder" kullanılır ve 2. parametre olan "id" bu alana bağlanır.
	*/
	rows, err := productModel.Db.Query("SELECT * FROM Product WHERE id = ?", id)
	if err != nil {
		return entities.Product{}, err // ! Eğer sorgu çalışmazsa hata döner "err"
	} else {
		product := entities.Product{} //* Döndürülecek product nesnesi boş oluşturulur.
		//* Bu sorgu normalde "tek satır" döndürecektir fakat "Next() döngüsü" olduğu için en fazla "bir" defa çalışır.
		for rows.Next() {
			var id int64
			var name string
			var price float32
			var quantity int64
			var status bool

			//* rows.Scan() dönen satırı değişkenlere aktarır. Tip uyuşmazlığı olursa "err2" döner.
			err2 := rows.Scan(&id, &name, &price, &quantity, &status)
			if err2 != nil {
				return entities.Product{}, err2 // ! Okuma sırasında hata olursa boş bir product ve err2 döner.
			} else {
				product = entities.Product{id, name, price, quantity, status} //* Hata yoksa değerler yazılır.
			}
		}
		return product, nil //* Başarılıysa product, değilse nil(boş struct) döner.
	}
}

// * Status değere göre Product listeleyen fonksiyon.
func (productModel ProductModel) FindByStatus(status bool) ([]entities.Product, error) {

	//* Verilen status değerine göre ürünleri getiren "STORED PROCEDURE" çağırılır. "?" değerine status geçer.
	rows, err := productModel.Db.Query("Call findByStatus(?)", status)
	if err != nil {
		return nil, err // ! "STORED PROCEDURE" çalışırken bir hata olursa nil ve err dön.
	} else {
		products := []entities.Product{} //* Productları tutmak için boş bir slice.
		//* DB'den dönen her kolon için uygun tiplerde değişken hazırlanır.
		for rows.Next() {
			var id int64
			var name string
			var price float32
			var quantity int64
			var status bool

			err2 := rows.Scan(&id, &name, &price, &quantity, &status)
			if err2 != nil {
				return nil, err2
			} else {
				product := entities.Product{id, name, price, quantity, status} //* scan başarılıysa product struct oluşturulur.
				products = append(products, product)                           //* product, struct içine eklenir.
			}
		}
		return products, nil
	}
}

// * Fiyat aralığına göre Productları listeler.
func (productModel ProductModel) FindPriceBetween(min, max float64) ([]entities.Product, error) {

	//* 2 Parametreli sorgu, "STORED PROCEDURE". NOT: MySQL'in bazı sürümlerinde sorun yaratabilir.
	rows, err := productModel.Db.Query("Call findPriceBetween(?, ?)", min, max)
	if err != nil {
		return nil, err
	} else {
		products := []entities.Product{}
		//* Dönen satırları okuma kısmı diğerleri aynı.
		for rows.Next() {
			var id int64
			var name string
			var price float32
			var quantity int64
			var status bool

			err2 := rows.Scan(&id, &name, &price, &quantity, &status)
			if err2 != nil {
				return nil, err2
			} else {
				product := entities.Product{id, name, price, quantity, status}
				products = append(products, product)
			}
		}
		return products, nil // * BU FONKSİYONUN DÖNÜŞÜ LİSTE(SLICE), ÇÜNKÜ ÇOKLU KAYIT BEKLENİR.
	}
}

// * Yeni bir Product oluşturuyoruz.
func (productModel ProductModel) Create(product *entities.Product) error {

	/*
		*FARK1: Bu Fonksiyon SELECT veya CALL yapmıyor; "INSERT" işlemi yapar.
		TODO: FARK2: "Exec()" kullanılıyor. Çünkü geriye bir sonuç dönmeyecek.
	*/
	result, err := productModel.Db.Exec("INSERT INTO Product(name, price, quantity, status) VALUES (?, ?, ?, ?)", product.Name, product.Price, product.Quantity, product.Status)
	if err != nil {
		return err // ! "INSERT" başarısız olursa doğrudan hata döner.
	} else {
		product.ID, _ = result.LastInsertId() // * FARK3: "INSERT" işleminden sonra oluşan ID'yi almak için "LastInsertId()" kullandık.
		return nil                            // * İşlem başarılıysa "NİL" dön.
	}
}

// * Bir Product'u günceller.
func (productModel ProductModel) Update(product entities.Product) (int64, error) {

	/*
	* FARK1: SELECT ve CALL yapmıyor. "UPDATE" işlemi yapar.
	* FARK2: Exec() kullanılır çünkü sonuç dönmez.
	 */
	result, err := productModel.Db.Exec("UPDATE Product SET name = ?, price = ?, quantity = ?, status = ? WHERE id = ?",
		product.Name,
		product.Price,
		product.Quantity,
		product.Status,
		product.ID)
	if err != nil {
		return 0, err // ! Update hatası sonrası 0 ve err döner.
	} else {
		return result.RowsAffected() //* FARK3: "UPDATE" sonrası kaç satırın etkilendiği döndürülür.
	}
}

// * Bir ID'ye göre Product siler.
func (productModel ProductModel) Delete(id int64) (int64, error) {

	/*
	* FARK1: "DELETE" işlemi yapar.
	* FARK2: "WHERE = id = ?" kullanıldığı için tek bir kayıt silinir.
	 */
	result, err := productModel.Db.Exec("DELETE FROM Product WHERE id = ?", id)
	if err != nil {
		return 0, err // ! "DELETE" başarısız olursa 0 ve err.
	} else {
		return result.RowsAffected() //* FARK3: "DELETE" işlemi sonrası kaç satırın silindiğini alırız. 0 → Kayıt yok, 1 → Başarılı.
	}
}
