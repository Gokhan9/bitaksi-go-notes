package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
)

type Customer struct {
	ID   int
	Name string
}

type Product struct {
	ID    int
	Name  string
	Price float64
}

type Order struct {
	OrderID  int
	Customer Customer
	Product  Product
	Quantity int
}

//* METODS

func (o Order) CalculateTotal() float64 {
	return o.Product.Price * float64(o.Quantity)
}

func (o Order) GetCustomerInfo() string {
	return fmt.Sprintf("Customer: %s (ID: %d)", o.Customer.Name, o.Customer.ID)
}

func (o Order) GetProductSummary() string {
	return fmt.Sprintf("%s x%d", o.Product.Name, o.Quantity)
}

func main() {

	order := Order{
		Customer: Customer{
			ID:   1,
			Name: "Gökhan CÖMERT",
		},
		Product: Product{
			ID:    101,
			Name:  "Laptop",
			Price: 24000.99,
		},
		Quantity: 2,
	}

	fmt.Println(order.GetCustomerInfo())
	fmt.Println(order.GetProductSummary())
	fmt.Printf("TOTAL: %.2f TL\n", order.CalculateTotal())

	jsonData, err := json.Marshal(order)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	err = ioutil.WriteFile("demo.txt", jsonData, 0666)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("dosya oluşturuldu..")

}
