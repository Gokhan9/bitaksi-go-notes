package main

import (
	"fmt"
	"time"
)

func main() {

	order := &Order{
		Id: 1001,
		Customer: Customer{
			FirstName: "Gökhan",
			LastName:  "Cömert",
			Email:     "gokhan@example.com",
			Phone:     "2135213",
			Addresses: []Address{
				{
					Street:            "1 Mission Street",
					City:              "San Francisco",
					State:             "CA",
					Zip:               "94105",
					IsShippingAddress: true,
				},
				{
					Street: "49 Stevenson Street",
					City:   "San Francisco",
					State:  "CA",
					Zip:    "94105",
				},
			},
		},

		Status:   "Placed",
		PlacedOn: time.Date(2016, time.April, 10, 0, 0, 0, 0, time.UTC),
		OrderItems: []OrderItem{
			{
				Product: Product{
					Code:        "knd100",
					Name:        "Kindly Voyage",
					Description: "Kindle voyage wifi, 6 high revolution display",
					UnitPrice:   220,
				},
				Quantity: 1,
			},
			{
				Product: Product{
					Code:        "fint101",
					Name:        "Kindle Case",
					Description: "Fintie kindle voyage smartshell case",
					UnitPrice:   10,
				},
				Quantity: 2,
			},
		},
	}
	fmt.Println(order.ToString())
	//Change order status
	order.ChangeStatus("Processing")
	fmt.Println("\n")
	fmt.Println(order.ToString())
}
