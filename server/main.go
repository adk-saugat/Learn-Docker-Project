package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type MenuItem struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Order struct {
	ID     string `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"`
}

var menu = []MenuItem{
	{ID: "1", Name: "Espresso", Price: 3.50},
	{ID: "2", Name: "Latte", Price: 5.00},
	{ID: "3", Name: "Cappuccino", Price: 4.50},
	{ID: "4", Name: "Mocha", Price: 5.50},
}

var orders = []Order{}
var orderID = 1

func main() {
	r := gin.Default()

	r.GET("/menu", func(c *gin.Context) {
		c.JSON(http.StatusOK, menu)
	})

	r.POST("/orders", func(c *gin.Context) {
		var req struct {
			Item string `json:"item"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		order := Order{ID: string(rune('0' + orderID)), Item: req.Item, Status: "pending"}
		orderID++
		orders = append(orders, order)
		c.JSON(http.StatusCreated, order)
	})

	r.Run(":8080")
}
