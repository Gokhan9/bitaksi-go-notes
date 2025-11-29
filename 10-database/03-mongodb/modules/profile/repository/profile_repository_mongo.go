package repository

import (
	"model"
	"time"

	"gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

// * Internal Object - MongoDB bağlantısı ve kullanılacak koleksiyonu tutar.
// * db → hangi veritabanına bağlanacağını, collection → hangi koleksiyonda işlem yapılacağını belirtir.
type profileRepositoryMongo struct {
	db         *mgo.Database
	collection string
}

// * DB Bağlantısı ve Collection adıyla yeni bir "profileRepositoryMongo" oluşturur. "REPOSITORY" görevi görür.
func NewProfileRepositoryMongo(db *mgo.Database, collection string) *profileRepositoryMongo {
	return &profileRepositoryMongo{
		db:         db,
		collection: collection,
	}
}

// * SAVE - Yeni profil kaydı oluşturmak. - Insert ile doğrudan MongoDB'ye ekler. Hata varsa geri döner.
func (r *profileRepositoryMongo) Save(profile *model.Profile) error {
	err := r.db.C(r.collection).Insert(profile)
	return err
}

// * UPDATE - "ID" değerine göre kaydı günceller.
// * Güncellemeden önce "profile.UpdateAt = time.Now()" ile güncellenme tarihi ayarlanır. Update fonksiyonu ile eşleşen "ID" kaydının tamamı yeni "Profile" ile değişir.
func (r *profileRepositoryMongo) Update(id string, profile *model.Profile) error {
	profile.UpdateAt = time.Now()
	err := r.db.C(r.collection).Update(bson.M{"id": id}, profile)
	return err
}

// * DELETE - "ID" değerine göre kaydı siler.
func (r *profileRepositoryMongo) Delete(id string) error {
	err := r.db.C(r.collection).Remove(bson.M{"id": id})
	return err
}

// * FindByID - "ID" kriteriyle tek bir profili arar. Bulursa pointer döndürür, bulamazsa err.
func (r *profileRepositoryMongo) FindByID(id string) (*model.Profile, error) {
	var profile model.Profile                                        // ? Bellekte "BOŞ BİR PROFILE" oluştur. "MONGODB'DEN ÇEKİLEN KAYIT BU NESNE İÇİNE DOLDURULACAK."
	err := r.db.C(r.collection).Find(bson.M{"id": id}).One(&profile) //*MongoDB’den dönen belgeyi profile değişkeninin içine yazabilmek için onun adresini (&profile) bekler.
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// * FindAll - Bütün profile'leri çeker.
// * Find(bson.M{}) tüm kayıtları getirir.
func (r *profileRepositoryMongo) FindAll() (model.Profiles, error) {
	var profiles model.Profiles                               //* "var profiles []model.Profile" yapısıda kullanılabilir. Boş bir slice oluşturur. Çünkü:
	err := r.db.C(r.collection).Find(bson.M{}).All(&profiles) // * MongoDB'den gelen birçok kaydı "profiles" değişkenine doldurur.
	if err != nil {
		return nil, err
	}
	return profiles, nil
}
