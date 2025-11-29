package main

import "fmt"

//* Account → Struct
//* İçinde bakiye(balance) bilgisi tutulur.
type Account struct {
	balance float32
}

//* AvailableFunds → Account'un mevcut bakiyesini döndürür.
func (a *Account) AvailableFunds() float32 {
	fmt.Println("Listing available FUNDS:", a.balance)
	return a.balance
}

//* Deposit → Hesaba para ekler.
func (a *Account) Deposit(amount float32) {
	a.balance += amount
	fmt.Println("DEPOSITED:", amount)
}

//* CreditAccount → Struct → Bir kredi hesabı yapısı.
//! İçerisine "Account" EMBED edildiği için tüm "Account" metodlarına sahiptir.
//* Ayrıca kendi içinde "limit" alanıda bulunur.
type CreditAccount struct {
	Account // type embedd
	limit   float32
}

//* AvailableCredits → Bu kredi hesabının kullanılabilir kredi limitini döner.
func (c *CreditAccount) AvailableCredits() float32 {
	fmt.Println("Available Credit Limit:", c.limit)
	return c.limit
}

func main() {

	//! Normal hesap oluşturur.
	a := &Account{balance: 100}
	a.AvailableFunds() //* Mevcut bakiye yazdırılır
	a.Deposit(20)      //* 20 Eklenir
	a.AvailableFunds() //* Tekrar güncel bakiye yazdırılır.

	fmt.Println()

	//* "CreditAccount" oluşturulur.
	//* "Account" gömüldüğü için başlangıç bakiyesi "Account{250}" olarak verilir.
	ca := &CreditAccount{
		Account: Account{250}, //* Başlangıç Bakiyesi
		limit:   2000,         //* Kredi Limiti
	}

	ca.AvailableFunds()   //! "CreditAccount" içerisine "embedded" edilmiş "Account" içinde ki bakiyeyi gösterir.
	ca.AvailableCredits() //* Kredi limitini gösterir.
	ca.Deposit(100)       //* Account içinde ki balance arttırılır.
	ca.AvailableFunds()   //? Yeni bakiye yazdırılır.
}
