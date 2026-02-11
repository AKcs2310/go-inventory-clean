package usecase

import (
	"inventory-api/internal/domain"
	"inventory-api/internal/repository"
)

type ProductUsecase struct {
	repo *repository.ProductRepository
}

func NewProductUsecase(r *repository.ProductRepository) *ProductUsecase {
	return &ProductUsecase{repo: r}
}

func (u *ProductUsecase) GetProducts() ([]domain.Product, error) {
	return u.repo.GetAll()
}
func (u *ProductUsecase) GetProductByID(id string) (*domain.Product, error) {
	return u.repo.GetByID(id)
}
func (u *ProductUsecase) CreateProduct(product *domain.Product) error {
	return u.repo.Create(product)
}
