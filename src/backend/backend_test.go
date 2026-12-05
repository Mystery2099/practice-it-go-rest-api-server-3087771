package backend_test

import (
	"bytes"
	_ "database/sql"
	"encoding/json/v2"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"example.com/backend"
)

var a backend.App

const tableProductCreationQuery = `CREATE TABLE IF NOT EXISTS products(
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    productCode VARCHAR(25) NOT NULL,
    name VARCHAR(256) NOT NULL,
    inventory INT NOT NULL,
    price int not null,
    status varchar(64) not null
    )`

const tableOrderCreationQuery = `CREATE TABLE IF NOT EXISTS orders(
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    customerName VARCHAR(50) NOT NULL,
    total INT NOT NULL,
    status varchar(25) NOT NULL
)`
const tableOrderItemCreationQuery = `CREATE TABLE IF NOT EXISTS order_items(
    order_id INT NOT NULL,
    product_id INT NOT NULL,
    quantity INT NOT NULL,
    FOREIGN KEY (order_id) references orders(id),
    FOREIGN KEY (product_id) references products(id),
    PRIMARY KEY (order_id, product_id)
)`

func TestMain(m *testing.M) {
	a = backend.App{}
	a.Initialize()
	ensureTableExists()
	code := m.Run()

	clearProductTable()
	clearOrderTable()
	clearOrderItemTable()
	os.Exit(code)
}

func clearOrderItemTable() {
	a.Db.Exec("DELETE FROM order_items")
}

func clearOrderTable() {
	a.Db.Exec("DELETE FROM orders")
	a.Db.Exec("DELETE FROM sqlite_sequence WHERE name = 'orders'")
}

func clearProductTable() {
	a.Db.Exec("DELETE FROM products")
	a.Db.Exec("DELETE FROM sqlite_sequence where name = 'products'")
}

func ensureTableExists() {

	if _, err := a.Db.Exec(tableProductCreationQuery); err != nil {
		log.Fatal(err)
	}
	if _, err := a.Db.Exec(tableOrderCreationQuery); err != nil {
		log.Fatal(err)
	}
	if _, err := a.Db.Exec(tableOrderItemCreationQuery); err != nil {
		log.Fatal(err)
	}
}

func TestGetNonExistentProduct(t *testing.T) {
	clearProductTable()

	req, _ := http.NewRequest("GET", "/product/11", nil)
	response := executeRequest(req)

	checkResponseCode(t, http.StatusInternalServerError, response.Code)

	var m map[string]string
	json.Unmarshal(response.Body.Bytes(), &m)
	if m["error"] != "sql: no rows in result set" {
		t.Errorf("Expected the 'error' key of the response to be set to 'sql:no rows in result set'. Got '%s'", m["error"])
	}
}

func TestCreateProduct(t *testing.T) {
	clearProductTable()

	payload := []byte(`{"productCode":"TEST12345", "name":"ProductTest", "inventory":1,"price":1, "status":"testing"}`)

	req, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(payload))
	response := executeRequest(req)

	checkResponseCode(t, http.StatusOK, response.Code)

	var m map[string]interface{}
	json.Unmarshal(response.Body.Bytes(), &m)

	if m["productCode"] != "TEST12345" {
		t.Errorf("Expected productCode to be 'TEST12345'. Got '%v'", m["productCode"])
	}
	if m["name"] != "ProductTest" {
		t.Errorf("Expected name to be 'ProductTest'. Got '%v'", m["name"])
	}
	if m["inventory"] != 1.0 {
		t.Errorf("Expected inventory to be '1'. Got '%v'", m["inventory"])

	}
	if m["price"] != 1.0 {
		t.Errorf("Expected price to be '1'. Got '%v'", m["price"])
	}
	if m["status"] != "testing" {
		t.Errorf("Expected status to be 'testing'. Got '%v'", m["status"])
	}

	if m["id"] != 1.0 {
		t.Errorf("Expected id to be '1'. Got '%v'", m["id"])
	}
}

func TestGetProduct(t *testing.T) {
	clearProductTable()
	addProducts(1)

	req, _ := http.NewRequest("GET", "/product/1", nil)
	response := executeRequest(req)

	checkResponseCode(t, http.StatusOK, response.Code)

}

func addProducts(count int) {
	if count < 1 {
		count = 1
	}
	for i := 0; i < count; i++ {
		a.Db.Exec(
			"insert into products(productCode, name, inventory, price, status) values(?, ?, ?, ?, ?)",
			"ABC123"+strconv.Itoa(i),
			"Product"+strconv.Itoa(i),
			i,
			i,
			"test"+strconv.Itoa(i),
		)
	}
}

func TestGetNonExistentOrder(t *testing.T) {
	clearOrderTable()
	req, _ := http.NewRequest("GET", "/order/11", nil)
	response := executeRequest(req)

	checkResponseCode(t, http.StatusInternalServerError, response.Code)

	var m map[string]string
	json.Unmarshal(response.Body.Bytes(), &m)
	if m["error"] != "sql: no rows in result set" {
		t.Errorf("Expected the 'error' key of the response to be set to 'sql:no rows in result set'. Got '%s'", m["error"])
	}
}

func TestCreateOrder(t *testing.T) {
	clearOrderTable()

	payload := []byte(`{"customerName":"CustomerTest", "total":1, "status":"testing"}`)

	req, _ := http.NewRequest("POST", "/orders", bytes.NewBuffer(payload))
	response := executeRequest(req)

	checkResponseCode(t, http.StatusOK, response.Code)

	var m map[string]interface{}
	json.Unmarshal(response.Body.Bytes(), &m)

	if m["customerName"] != "CustomerTest" {
		t.Errorf("Expected customerName to be 'CustomerTest'. Got '%v'", m["customerName"])
	}
	if m["total"] != 1.0 {
		t.Errorf("Expected total to be '1'. Got '%v'", m["total"])
	}
	if m["status"] != "testing" {
		t.Errorf("Expected status to be 'testing'. Got '%v'", m["status"])
	}
	if m["id"] != 1.0 {
		t.Errorf("Expected id to be '1'. Got '%v'", m["id"])
	}
}

func TestGetOrder(t *testing.T) {
	clearOrderTable()
	addOrders(1)
	req, _ := http.NewRequest("GET", "/order/1", nil)
	response := executeRequest(req)
	checkResponseCode(t, http.StatusOK, response.Code)
}

func addOrders(count int) {
	if count < 1 {
		count = 1
	}
	for i := 0; i < count; i++ {
		a.Db.Exec(
			"insert into orders(customerName, total, status) values(?, ?, ?)",
			"Customer"+strconv.Itoa(i),
			i,
			"test"+strconv.Itoa(i),
		)
	}
}

func TestCreateOrderItem(t *testing.T) {
	clearOrderItemTable()

	addProducts(1)
	addOrders(1)

	payload := []byte(`[{"order_id":1, "product_id":1, "quantity":1}]`)

	req, _ := http.NewRequest("POST", "/orderitems", bytes.NewBuffer(payload))
	response := executeRequest(req)

	checkResponseCode(t, http.StatusOK, response.Code)

	var items []map[string]interface{}
	if err := json.Unmarshal(response.Body.Bytes(), &items); err != nil {
		t.Fatalf("Could not decode order items response: %v; body: %s", err, response.Body.String())
	}
	if len(items) != 1 {
		t.Fatalf("Expected one order item. Got %d", len(items))
	}
	m := items[0]

	if m["order_id"] != 1.0 {
		t.Errorf("Expected order_id to be '1'. Got '%v'", m["order_id"])
	}
	if m["product_id"] != 1.0 {
		t.Errorf("Expected product_id to be '1'. Got '%v'", m["product_id"])
	}
	if m["quantity"] != 1.0 {
		t.Errorf("Expected quantity to be '1'. Got '%v'", m["quantity"])
	}
}

func executeRequest(req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	a.Router.ServeHTTP(rr, req)

	return rr
}

func checkResponseCode(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Errorf("Expected response code %d. Got %d\n", expected, actual)
	}

}
