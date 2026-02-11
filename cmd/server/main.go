package main

import (
	"inventory-api/database"
	handler "inventory-api/internal/delivery/http"
	"inventory-api/internal/repository"
	"inventory-api/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDB()

	repo := repository.NewProductRepository()
	use := usecase.NewProductUsecase(repo)
	h := handler.NewProductHandler(use)

	r := gin.Default()
	r.GET("/products", h.GetProducts)
	r.GET("/products/:id", h.GetProductByID)
	r.POST("/products", h.CreateProduct) // NEW

	r.Run(":8080")
}
