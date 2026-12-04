package backend

type order struct {
	ID           int    `json:"id"`
	CustomerName string `json:"customer_name"`
	Total        int    `json:"total"`
	Status       string `json:"status"`
}

type orderItem struct {
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}
