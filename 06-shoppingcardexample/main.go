package main

import "fmt"

func main() {

	cart := Cart{}

	//PRODUCTS
	apple := Product{ID: 1, Name: "Elma", Price: 2.45}
	bread := Product{ID: 2, Name: "Ekmek", Price: 3.50}
	milk := Product{ID: 3, Name: "Milk", Price: 4.50}

	cart.AddProduct(apple)
	cart.AddProduct(bread)
	cart.AddProduct(milk)

	fmt.Println("Sepete Ürünler Eklendi.")
	cart.PrintItems()

	fmt.Println("2 ID'li ürün (Ekmek) siliniyor...")
	removed := cart.RemoveProductWithId(2)
	fmt.Println("Çıkarılmadan önce ürünler:", cart.Items)

	if removed {
		fmt.Println("Ürün başarıyla çıkarıldı")
	} else {
		fmt.Println("Ürün bulunamadı..")
	}

	cart.PrintItems()

	fmt.Printf("Toplam Fiyat : %.2f\n", cart.Total())

	/* 	//hesaplama
	   	fmt.Printf("Sepette yer alan ürünlerin sayısı : %d\n", len(cart.Items))
	   	fmt.Printf("Toplam Fiyat : %.2f\n", cart.Total())

	   	indirimliTutar := cart.ApplyDiscount(10)
	   	fmt.Printf("%%10 İndirimli Toplam : %.2f TL\n", indirimliTutar) */

}

// Base Struct - Product Ürün Yapısı
type Product struct {
	ID    int
	Name  string
	Price float64
}

type Cart struct {
	Items []Product
}

type CartItem struct {
	Product  Product
	Quantity int
}

// toplam tutara indirim uygula
func (c *Cart) ApplyDiscount(rate float64) float64 {
	total := c.Total()
	discountAmount := total * rate / 100
	return total - discountAmount
}

// toplam fiyat hesaplama
func (c *Cart) Total() float64 {
	var total float64
	for _, item := range c.Items {
		total += item.Price
	}
	return total
}

// sepete ürün ekleme
func (c *Cart) AddProduct(p Product) {
	c.Items = append(c.Items, p)
}

// isme göre ürün çıkarma
func (c *Cart) RemoveProductWithId(ID int) bool {
	for i, item := range c.Items {
		if item.ID == ID {
			c.Items = append(c.Items[:i], c.Items[i+1:]...)
			return true
		}
	}
	return false
}

//ürün sepette var mı?
func (c *Cart) Contains(name string) bool {
	for _, item := range c.Items {
		if item.Name == name {
			return true
		}
	}
	return false
}

// pahalı ürünü bul
func (c *Cart) FindMostExpensiveProduct() *Product {
	if len(c.Items) == 0 {
		return nil
	}

	expensive := c.Items[0]
	for _, item := range c.Items {
		if item.Price > expensive.Price {
			expensive = item
		}
	}
	return &expensive
}

// ucuz ürünü bul
func (c *Cart) FindCheapestProduct() *Product {
	if len(c.Items) == 0 {
		return nil
	}

	cheap := c.Items[0]
	for _, item := range c.Items {
		if item.Price < cheap.Price {
			cheap = item
		}
	}
	return &cheap
}

// ortalama fiyat hesaplar
func (c *Cart) AveragePrice() float64 {
	if len(c.Items) == 0 {
		return 0
	}

	return c.Total() / float64(len(c.Items))
}

// sepeti sil
func (c *Cart) ClearCart() {
	c.Items = []Product{}
}

func (c *Cart) PrintItems() {
	fmt.Println("\n --- Sepetteki Ürünler ---")
	fmt.Printf("%-5s %-10s %-10s\n", "ID", "Ürün", "Fiyat")
	fmt.Println("------------------------------")

	for _, item := range c.Items{
		fmt.Printf("%-5d %-10s %-10.2f\n", item.ID, item.Name, item.Price)
	}

	fmt.Println("------------------------------")
	fmt.Printf("Toplam: %.2f TL\n", c.Total())
	fmt.Println()
}
