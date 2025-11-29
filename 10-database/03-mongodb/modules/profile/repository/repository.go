package repository //* INTERFACE

import (
	"model"
)

// * ProfileRepository Interface
// * "Repository Deseni", DB işlemlerini tek bir soyut katmanda toplamak için kullanılır. Hangi DB (Mongo, Mysql) kullanıldığı önemli değil.
type ProfileRepository interface {
	Save(*model.Profile) error               // ? "Profile" nesnesini kaydetmek için kullanılır(Yeni profil ekler, hata varsa döner).
	Update(string, *model.Profile) error     // ? "Profile" güncellemek.(İlk parametre, güncellenecek profil ID'si, İkinci parametre, yeni profil verisi)
	Delete(string) error                     // ? "Profile" silmek.(Parametre, silinecek profilin ID'si)
	FindByID(string) (*model.Profile, error) // ? Belirli ID'ye sahip "Profile" bulur. Bulursa *Profile, bulamazsa "err"
	FindAll() (model.Profiles, error)        // ? Tüm "Profile" listeler. "[]Profile" tipinin alias'ı olduğundan bir dilim (slice) döner.
}
