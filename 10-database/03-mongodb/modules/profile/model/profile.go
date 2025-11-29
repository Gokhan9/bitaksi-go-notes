package model

import (
	"time"
)

// * MongoDB VERİLERİ binaryjson "bson" olarak tutar.
type Profile struct {
	ID        string    `bson:"id"` //? Struct'ta ki alan adı ne olursa olsun, MongoDB'ye kaydedilir ve okunurken "bson" adıyla kaydedilir.
	FirstName string    `bson:"first_name"`
	LastName  string    `bson:"last_name"`
	Email     string    `bson:"email"`
	Password  string    `bson:"password"`
	CreatedAt time.Time `bson:"created_at"`
	UpdateAt  time.Time `bson:"updated_at"`
}

type Profiles []Profile //* Birden fazla profili liste şeklinde saklamak için yazılmış "alias".
