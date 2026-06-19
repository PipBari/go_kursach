// Package repository defines data access contracts.
package repository

import (
	"context"

	"kursach_cars/internal/domain"
)

type CarRepository interface {
	GetByID(ctx context.Context, id int64) (domain.Car, error)
	List(ctx context.Context, filter domain.CarFilter) ([]domain.Car, error)
	Create(ctx context.Context, input domain.CreateCarInput) (domain.Car, error)
	Update(ctx context.Context, id int64, input domain.UpdateCarInput) (domain.Car, error)
	Delete(ctx context.Context, id int64) error
}

type ProductionLineRepository interface {
	List(ctx context.Context) ([]domain.ProductionLine, error)
}
