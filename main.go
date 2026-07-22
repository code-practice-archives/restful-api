package main

import (
	"log"

	"github.com/lllllan/restful/router"

	_ "github.com/lllllan/restful/docs" // swagger docs
)

// @title           Bookstore API
// @version         1.0
// @description     在线书店 REST API 练习骨架（占位实现，可在 Swagger UI 中浏览与调试）。
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http
func main() {
	r := router.Setup()

	log.Println("bookstore API listening on :8080")
	log.Println("swagger UI: http://localhost:8080/swagger/index.html")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
