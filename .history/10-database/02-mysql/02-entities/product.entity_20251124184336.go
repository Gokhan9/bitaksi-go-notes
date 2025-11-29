package entities

type Product struct {
	ID       int64   //* Ürünün benzersiz kimliği "(Primary Key)". "int64" kullanılmasının sebebi büyük ID değerlerini desteklemesidir.
	Name     string  //* Ürün adı. Metin olduğu için string veri tipi kullanılır.
	Price    float32 //* Ürün fiyatı. Genelde fiyatlar "float64" de olabilir, ancak burada "float32" tercih edilmiş.
	Quantity int64   //* Ürünün stok adedi. Genellikle sayısal büyük değerler için "int64" uygundur.
	Status   bool    //* Ürünün aktif/pasif durumu. true = aktif, false = pasif.
}
