package config //* uygulama yapılandırmasıyla ilgili kodların toplandığı yer. Bu, genelde veritabanı bağlantısı, ortam değişkenleri gibi ayarları içerir.

import (
	"database/sql" //* SQL bağlantıları için standart Go kütüphanesi

	_ "github.com/go-sql-driver/mysql"
)

// * GetMySQLDB, MySQL veritabanına bağlanmak için kullanılır.
// * Func, bir *sql.DB nesnesi ve bir hata (err) döndürür.
func GetMySQLDB() (db *sql.DB, err error) {

	//Veritabanı bağlantı parametreleri burada belirlenir.
	//Normalde bunlar ortam değişkenlerinden alınır.
	//! Gerçek bir bağlantıyı sürekli açık tutmak burada hata olur.
	dbDriver := "mysql"   //* Veritabanı sürücüsü
	dbUser := "root"      //* mysql kullanıcı adı
	dbPass := "123456"    //* mysql şifre
	dbName := "productdb" //* bağlanılacak veritabanı adı

	//sql.Open, Go'nun veritabanı kütüphanesiyle bağlantı kurmak içindir.
	//Bağlantı string'i MySQL formatında yazılır: "kullanici:şifre@/veritabani"
	//Gerçek bağlantı testi için "db.Ping()" kullanılır.
	db, err = sql.Open(dbDriver, dbUser+":"+dbPass+"@/"+dbName)
	return //* Fonksiyon db ve err değerlerini döndürür.
}

/*
db.Ping()


package config

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func GetMySQLDB() (*sql.DB, error) {

	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@/%s", dbUser, dbPass, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Gerçek bağlantıyı test et
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
*/
