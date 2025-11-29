// bir fonksiyon bağımsız çalışır ama bir metod bağlı çalışır
package main

import (
	"fmt"
	"strconv"
)

func main() {

	// User Veri Oluşturma Alanı V1

	//v1
	fmt.Println("Kullanıcı Oluşturma V1")

	user1 := &User{

		ID:        1,
		FirstName: "Gökhan",
		LastName:  "CÖMERT",
		UserName:  "GökhanCÖMERT",
		Age:       26,

		Pay: &Payment{
			Salary: 3555,
			Bonus:  850,
		},
	}

	fmt.Println(user1)
	fmt.Println(user1.GetFullName())
	fmt.Println(user1.GetPayment())
	fmt.Println("Maaş: " + strconv.FormatFloat(user1.GetPayment(), 'g', -1, 64))

	fmt.Println("\n")

	// User Veri Oluşturma Alanı V2

	//v2
	fmt.Println("Kullanıcı Oluşturma V2")

	user2 := newUser()
	user2.FirstName = "Gizem"
	user2.LastName = "CÖMERT"
	user2.Age = 25
	user2.UserName = "Gökhan CÖMERT"

	user2.Pay = &Payment{Salary: 755, Bonus: 955}
	fmt.Println(user2.GetFullName())
	fmt.Println(user2.GetPayment())
	fmt.Println("Maaş : " + strconv.FormatFloat(user2.GetPayment(), 'g', -1, 64))
}

// kullanıcı yapısı
type User struct {
	ID        int
	FirstName string
	LastName  string
	UserName  string
	Age       int
	Pay       *Payment
}

// kullanıcı constructor
func newUser() *User {
	u := new(User)
	u.Pay = NewPayment()
	return u
}

// ödeme yaısı
type Payment struct {
	Salary float64
	Bonus  float64
}

// ödeme constructoru
func NewPayment() *Payment {
	p := new(Payment)
	return p
}

// METODLAR
func (u User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

func (u *User) GetUserName() string {
	return u.UserName
}

func (u *User) GetPayment() float64 {
	pay := u.Pay.Salary + u.Pay.Bonus
	return pay
}

func (u *User) SetUserName(username string) *User {
	u.UserName = username
	return u
}

func (p *Payment) GetPayment(payment float64) *Payment {
	p.GetPayment(3.15)
	return p
}
