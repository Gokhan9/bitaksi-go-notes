package config

import (
	"os"

	mgo "gopkg.in/mgo.v2"
)

func GetMongoDB() (*mgo.Database, error) {

	//* os.Getenv(ortam değişkenini) okur.
	host := os.Getenv("MONGO_HOST")      //* MongoDB Sunucu Adresi
	dbName := os.Getenv("MONGO_DB_NAME") //* Bağlanılacak veritabanı adı.

	//* Host bilgisi okunur ve Bağlantı başarılı olursa(session - oturum) döner.
	session, err := mgo.Dial(host)
	if err != nil {
		return nil, err
	}

	db := session.DB(dbName) //* Bağlantı başarılıysa, belirtilen veritabanına bağlantı sağlanır.
	return db, nil           //* bağlanılan veritabanı döndürülür.
}
