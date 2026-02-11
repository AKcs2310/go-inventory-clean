package http

import (
	"inventory-api/internal/domain"
	"inventory-api/internal/usecase"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	usecase *usecase.ProductUsecase
}

func NewProductHandler(u *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{usecase: u}
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	products, err := h.usecase.GetProducts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(products) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "No products found"})
		return
	}

	c.JSON(http.StatusOK, products)
}
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	id := c.Param("id")

	product, err := h.usecase.GetProductByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "product not found",
		})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product domain.Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	// save product in DB
	if err := h.usecase.CreateProduct(&product); err != nil {
		c.JSON(500, gin.H{"error": "failed to create product"})
		return
	}

	// 🔥 CONCURRENCY PART — goroutine
	go func(p domain.Product) {
		time.Sleep(2 * time.Second) // simulate delay
		log.Println("📧 Email sent for product:", p.ProductName)
	}(product)

	c.JSON(201, gin.H{
		"message": "product created successfully",
	})
}
