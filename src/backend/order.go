package backend

import (
	"database/sql"
)

type order struct {
	ID           int         `json:"id"`
	CustomerName string      `json:"customerName"`
	Total        int         `json:"total"`
	Status       string      `json:"status"`
	Items        []orderItem `json:"items"`
}

type orderItem struct {
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

func getOrders(db *sql.DB) ([]order, error) {
	rows, err := db.Query("SELECT * FROM orders")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []order
	for rows.Next() {
		var o order
		if err := rows.Scan(&o.ID, &o.CustomerName, &o.Total, &o.Status); err != nil {
			return nil, err
		}

		err = o.getOrderItems(db)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	return orders, nil
}

func (o *order) getOrderItems(db *sql.DB) error {
	rows, err := db.Query("SELECT * FROM order_items WHERE order_id = ?", o.ID)
	if err != nil {
		return err
	}

	defer rows.Close()
	var orderItems []orderItem

	for rows.Next() {
		var oi orderItem
		if err := rows.Scan(&oi.OrderID, &oi.ProductID, &oi.Quantity); err != nil {
			return err
		}
		orderItems = append(orderItems, oi)
	}
	o.Items = orderItems
	return nil
}
