package repository

import (
	"inventory-api/database"
	"inventory-api/internal/domain"
)

type ProductRepository struct{}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (r *ProductRepository) GetAll() ([]domain.Product, error) {
	var products []domain.Product
	err := database.DB.Find(&products).Error
	return products, err
}
func (r *ProductRepository) GetByID(id string) (*domain.Product, error) {
	var product domain.Product

	err := database.DB.First(&product, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	return &product, nil
}
func (r *ProductRepository) Create(product *domain.Product) error {
	return database.DB.Create(product).Error
}
