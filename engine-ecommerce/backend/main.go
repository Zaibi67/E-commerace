package main

import (
	"database/sql"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"os"
	"time"
)

type App struct {
	DB     *sql.DB
	Secret []byte
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func main() {
	dsn := "postgres://" + env("POSTGRES_USER", "engine") + ":" + env("POSTGRES_PASSWORD", "engine_dev_password") + "@" + env("POSTGRES_HOST", "localhost") + ":" + env("POSTGRES_PORT", "5432") + "/" + env("POSTGRES_DB", "engine_store") + "?sslmode=disable"
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		log.Fatal(e)
	}
	db.SetMaxOpenConns(15)
	db.SetConnMaxLifetime(30 * time.Minute)
	if e = db.Ping(); e != nil {
		log.Fatal(e)
	}
	a := &App{DB: db, Secret: []byte(env("JWT_SECRET", "dev-secret-change-me"))}
	if e = a.migrate(); e != nil {
		log.Fatal(e)
	}
	r := gin.Default()
	r.Use(cors.New(cors.Config{AllowOrigins: []string{"http://localhost:3000"}, AllowMethods: []string{"GET", "POST", "OPTIONS"}, AllowHeaders: []string{"Origin", "Content-Type", "Authorization"}, AllowCredentials: true}))
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	api := r.Group("/api")
	api.GET("/products", a.products)
	api.GET("/products/:slug", a.product)
	api.GET("/blog", a.blog)
	api.POST("/contact", a.contact)
	api.POST("/auth/signup", a.signup)
	api.POST("/auth/login", a.login)
	api.GET("/auth/me", a.auth(), a.me)
	api.POST("/orders", a.auth(), a.createOrder)
	api.GET("/orders/:id", a.auth(), a.getOrder)
	log.Fatal(r.Run(":" + env("API_PORT", "8080")))
}
