package usecase

import (
	"context"

	"backend/internal/domain"
)

type productUsecase struct {
	productRepo domain.ProductRepository
}

func NewProductUsecase(repo domain.ProductRepository) domain.ProductUsecase {
	return &productUsecase{
		productRepo: repo,
	}
}

func (u *productUsecase) Fetch(ctx context.Context) ([]domain.Product, error) {
	return u.productRepo.Fetch(ctx)
}

func (u *productUsecase) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	return u.productRepo.GetByID(ctx, id)
}

func (u *productUsecase) Store(ctx context.Context, m *domain.Product) error {
	return u.productRepo.Store(ctx, m)
}

func (u *productUsecase) Update(ctx context.Context, m *domain.Product) error {
	return u.productRepo.Update(ctx, m)
}

func (u *productUsecase) Delete(ctx context.Context, id int64) error {
	return u.productRepo.Delete(ctx, id)
}
