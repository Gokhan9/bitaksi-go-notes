package main

import (
	"fmt"
	"time"
)

// * Address yapısı(struct), müşteri adres bilgilerini tutar.
// * "IsShippingAddress == true" olan adres sipariş gönderimi için kullanılır.
type Address struct {
	Street, City, State, Zip string
	IsShippingAddress        bool
}

// * Customer yapısı(struct), bir müşterinin temel bilgilerini ve birden fazla "ADRESİNİ" tutar.
type Customer struct {
	FirstName, LastName, Email, Phone string
	Addresses                         []Address //Listelenmiş customer adresler.
}

// * Customer bilgilerini tek satırda döner.
func (c Customer) ToString() string {
	return fmt.Sprintf("Customer: %s %s, Email: %s", c.FirstName, c.LastName, c.Email)
}

// * Müşterinin "IsShippingAddress == true" olan adresini döndürür.
func (c Customer) ShippingAdress() string {
	for _, v := range c.Addresses {
		if v.IsShippingAddress == true {
			return fmt.Sprintf("%s, %s, %s, %s", v.Street, v.City, v.State, v.Zip)
		}
	}
	return ""
}

// * Order yapısı(struct), bir siparişi temsil eder. "Customer" embedd edildiği için doğrudan "Customer" alanlarına erişilir.
type Order struct {
	Id         int
	Customer   //* EMBEDD
	PlacedOn   time.Time
	Status     string
	OrderItems []OrderItem
}

// * Sipariş durumunu değiştirir.
func (o *Order) ChangeStatus(newStatus string) {
	o.Status = newStatus
}

// * Siparişteki tüm ürünlerin toplam tutarını hesaplar.
func (o *Order) GrandTotal() float64 {

	var total float64

	for _, v := range o.OrderItems {
		total += v.Total()
	}
	return total
}

// * Siparişi detaylı string formatına çevirir.
func (order *Order) ToString() string {

	var orderStr string
	orderStr = fmt.Sprintf(
		"Order#: %d, OrderDate: %s, Status: %s, Grand Total: %f\n",
		order.Id,
		order.PlacedOn,
		order.Status,
		order.GrandTotal())

	orderStr += order.Customer.ToString()
	orderStr += fmt.Sprintf("\nOrder Items:")

	for _, v := range order.OrderItems {
		orderStr += fmt.Sprintf("\n")
		orderStr += v.ToString()
	}

	orderStr += fmt.Sprintf("\nShipping Address:")
	orderStr += order.Customer.ShippingAdress()
	return orderStr
}

// * OrderItem, siparişe eklenen tek bir kalemi temsil eder.
// * "Product" embedd edilmiş.
type OrderItem struct {
	Product
	Quantity int
}

// * Toplam = Birim fiyat × miktar
func (o OrderItem) Total() float64 {
	return float64(o.Quantity) * o.Product.UnitPrice
}

// * Ürün satırını string ifadeye çevir.
func (o OrderItem) ToString() string {
	iStr := fmt.Sprintf(
		"Code: %s, Product: %s -- %s, UnitPrice: %f, Quantity: %d, Total: %f",
		o.Product.Code,
		o.Product.Name,
		o.Product.Description,
		o.Product.UnitPrice,
		o.Quantity,
		o.Total())

	return iStr
}

// * Product yapısı ürün katalog bilgilerini içerir.
type Product struct {
	Code, Name, Description string
	UnitPrice               float64
}
