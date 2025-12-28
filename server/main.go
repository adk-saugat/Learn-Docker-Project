package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type MenuItem struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Order struct {
	ID     int    `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create menu table and seed data
	initDB()

	r := gin.Default()

	r.GET("/menu", getMenu)
	r.GET("/orders", getOrders)
	r.POST("/orders", createOrder)

	r.Run(":8080")
}

func initDB() {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS menu (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			price DECIMAL(10,2) NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			item TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending'
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Seed menu if empty
	var count int
	db.QueryRow("SELECT COUNT(*) FROM menu").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO menu (name, price) VALUES ('Espresso', 3.50)")
		db.Exec("INSERT INTO menu (name, price) VALUES ('Latte', 5.00)")
		db.Exec("INSERT INTO menu (name, price) VALUES ('Cappuccino', 4.50)")
		db.Exec("INSERT INTO menu (name, price) VALUES ('Mocha', 5.50)")
	}
}

func getMenu(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, price FROM menu")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var menu []MenuItem
	for rows.Next() {
		var item MenuItem
		rows.Scan(&item.ID, &item.Name, &item.Price)
		menu = append(menu, item)
	}

	c.JSON(http.StatusOK, menu)
}

func getOrders(c *gin.Context) {
	rows, err := db.Query("SELECT id, item, status FROM orders")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var order Order
		rows.Scan(&order.ID, &order.Item, &order.Status)
		orders = append(orders, order)
	}

	c.JSON(http.StatusOK, orders)
}

func createOrder(c *gin.Context) {
	var req struct {
		Item string `json:"item"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order Order
	err := db.QueryRow("INSERT INTO orders (item, status) VALUES ($1, 'pending') RETURNING id, item, status", req.Item).Scan(&order.ID, &order.Item, &order.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, order)
}
