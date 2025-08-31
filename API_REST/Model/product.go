package model

type Product struct {
	ID    int     `Json:"id_product"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}
