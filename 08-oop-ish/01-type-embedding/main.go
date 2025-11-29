package main

import "fmt"

//* Account adında bir "struct" tanımlıyoruz, şuan bir değer içermiyor.
type Account struct {
}

//* GO PROGRAMLAMA'DA Inheritance yerine EMBEDDING KULLANILIR.
//* Go dilinde kalıtım yoktur, bunun yerine "struct" içine başka bir "struct" gömülerek(embeed) davranış kazanılır. (composition over inheritance).
//* func (a *Account) Pinleme - İğneleme. Function-Metod arası fark.
//! (a *Account) → BU BİR METOD TANIMI. Fonksiyon ile Metod arasında ki fark: Metodun bir "RECEIVER"'ı var. Burada RECEIVER: *Account (Pointer Receiver.)
func (a *Account) AvailableFunds() float32 {
	fmt.Println("Listing avaliable funds.")
	return 0
}

//* (a *Account) yapısına bağlı başka bir METOD. Bir ödeme işleme davranışını simüle eder.
func (a *Account) ProcessPayment(amount float32) bool {
	fmt.Println("Processing payments")
	return true
}

//* CreditAccount isminde bir struct(yapı).
//! İçerisine "Account" gömülüyor(embedding)
//* Bu sayede "CreditAccount", "Account"'un metodlarını miras almış gibi kullanılabilir.
type CreditAccount struct {
	Account //* TYPE EMBEDDING Yöntemi
}

func main() {

	//* Account örneği oluşturup metod çağırdık.
	a := &Account{}
	a.AvailableFunds()

	//* CreditAccount örneği oluşturup metod çağırdık.
	ca := &CreditAccount{}
	ca.AvailableFunds()
	ca.ProcessPayment(3.2)
}
