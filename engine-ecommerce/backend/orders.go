package main

import (
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"strings"
	"time"
)

type orderItemInput struct {
	ProductID int64 `json:"productId"`
	Quantity  int   `json:"quantity"`
}
type checkoutInput struct {
	Items         []orderItemInput `json:"items"`
	PaymentMethod string           `json:"paymentMethod"`
	FullName      string           `json:"fullName"`
	Email         string           `json:"email"`
	Phone         string           `json:"phone"`
	Address       string           `json:"address"`
	City          string           `json:"city"`
}

func (a *App) createOrder(c *gin.Context) {
	var in checkoutInput
	if c.ShouldBindJSON(&in) != nil || len(in.Items) == 0 || len(in.Items) > 50 || strings.TrimSpace(in.FullName) == "" || !strings.Contains(in.Email, "@") || strings.TrimSpace(in.Phone) == "" || strings.TrimSpace(in.Address) == "" || strings.TrimSpace(in.City) == "" || (in.PaymentMethod != "cash_on_delivery" && in.PaymentMethod != "demo_card") {
		c.JSON(400, gin.H{"error": "Please complete checkout details and choose a payment method"})
		return
	}
	tx, e := a.DB.Begin()
	if e != nil {
		c.JSON(500, gin.H{"error": "Could not start order"})
		return
	}
	defer tx.Rollback()
	type line struct {
		id    int64
		name  string
		price float64
		qty   int
	}
	lines := []line{}
	total := 0.0
	for _, it := range in.Items {
		if it.ProductID < 1 || it.Quantity < 1 || it.Quantity > 99 {
			c.JSON(400, gin.H{"error": "Invalid cart item"})
			return
		}
		var l line
		var stock int
		e = tx.QueryRow(`SELECT id,name,price,stock FROM products WHERE id=$1 FOR UPDATE`, it.ProductID).Scan(&l.id, &l.name, &l.price, &stock)
		if e == sql.ErrNoRows {
			c.JSON(400, gin.H{"error": "A product in your cart no longer exists"})
			return
		}
		if e != nil {
			c.JSON(500, gin.H{"error": "Could not validate products"})
			return
		}
		if stock < it.Quantity {
			c.JSON(409, gin.H{"error": fmt.Sprintf("Not enough stock for %s", l.name)})
			return
		}
		l.qty = it.Quantity
		lines = append(lines, l)
		total += l.price * float64(l.qty)
	}
	uid := c.GetInt64("uid")
	orderNo := fmt.Sprintf("ENG-%d-%d", time.Now().Unix(), uid)
	status := "pending"
	paymentStatus := "unpaid"
	if in.PaymentMethod == "demo_card" {
		status = "confirmed"
		paymentStatus = "paid_demo"
	}
	var orderID int64
	e = tx.QueryRow(`INSERT INTO orders(user_id,order_number,full_name,email,phone,address,city,payment_method,payment_status,status,total) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`, uid, orderNo, in.FullName, in.Email, in.Phone, in.Address, in.City, in.PaymentMethod, paymentStatus, status, total).Scan(&orderID)
	if e != nil {
		c.JSON(500, gin.H{"error": "Could not create order"})
		return
	}
	for _, l := range lines {
		_, e = tx.Exec(`INSERT INTO order_items(order_id,product_id,product_name,unit_price,quantity,line_total) VALUES($1,$2,$3,$4,$5,$6)`, orderID, l.id, l.name, l.price, l.qty, l.price*float64(l.qty))
		if e != nil {
			c.JSON(500, gin.H{"error": "Could not save order items"})
			return
		}
		_, e = tx.Exec(`UPDATE products SET stock=stock-$1 WHERE id=$2`, l.qty, l.id)
		if e != nil {
			c.JSON(500, gin.H{"error": "Could not update stock"})
			return
		}
	}
	if e = tx.Commit(); e != nil {
		c.JSON(500, gin.H{"error": "Could not complete order"})
		return
	}
	c.JSON(201, gin.H{"orderId": orderID, "orderNumber": orderNo, "paymentStatus": paymentStatus, "status": status, "message": "Order placed successfully"})
}
func (a *App) getOrder(c *gin.Context) {
	var id int64
	if _, e := fmt.Sscan(c.Param("id"), &id); e != nil || id < 1 {
		c.JSON(400, gin.H{"error": "Invalid order ID"})
		return
	}
	var o struct {
		ID            int64     `json:"id"`
		Number        string    `json:"-"`
		FullName      string    `json:"-"`
		Email         string    `json:"-"`
		Phone         string    `json:"-"`
		Address       string    `json:"-"`
		City          string    `json:"-"`
		PaymentMethod string    `json:"-"`
		PaymentStatus string    `json:"-"`
		Status        string    `json:"-"`
		Total         float64   `json:"total"`
		CreatedAt     time.Time `json:"createdAt"`
	}
	e := a.DB.QueryRow(`SELECT id,order_number,full_name,email,phone,address,city,payment_method,payment_status,status,total,created_at FROM orders WHERE id=$1 AND user_id=$2`, id, c.GetInt64("uid")).Scan(&o.ID, &o.Number, &o.FullName, &o.Email, &o.Phone, &o.Address, &o.City, &o.PaymentMethod, &o.PaymentStatus, &o.Status, &o.Total, &o.CreatedAt)
	if e != nil {
		c.JSON(404, gin.H{"error": "Order not found"})
		return
	}
	rows, e := a.DB.Query(`SELECT product_id,product_name,unit_price,quantity,line_total FROM order_items WHERE order_id=$1 ORDER BY id`, id)
	if e != nil {
		c.JSON(500, gin.H{"error": "Could not load bill"})
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var pid int64
		var name string
		var price, sub float64
		var qty int
		if rows.Scan(&pid, &name, &price, &qty, &sub) == nil {
			items = append(items, gin.H{"productId": pid, "name": name, "unitPrice": price, "quantity": qty, "lineTotal": sub})
		}
	}
	c.JSON(200, gin.H{"order": gin.H{"id": o.ID, "orderNumber": o.Number, "fullName": o.FullName, "email": o.Email, "phone": o.Phone, "address": o.Address, "city": o.City, "paymentMethod": o.PaymentMethod, "paymentStatus": o.PaymentStatus, "status": o.Status, "total": o.Total, "createdAt": o.CreatedAt, "items": items}})
}
