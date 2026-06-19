// Package service contains business operations for the application.
package service

import (
	"context"
	"fmt"
	"log/slog"

	"kursach_cars/internal/domain"
	"kursach_cars/internal/repository"
)

type CarService struct {
	repo   repository.CarRepository
	logger *slog.Logger
}

func NewCarService(repo repository.CarRepository, logger *slog.Logger) *CarService {
	return &CarService{repo: repo, logger: logger}
}

func (s *CarService) GetByID(ctx context.Context, id int64) (domain.Car, error) {
	car, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Car{}, fmt.Errorf("service get car: %w", err)
	}
	return car, nil
}

func (s *CarService) List(ctx context.Context, filter domain.CarFilter) ([]domain.Car, error) {
	cars, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("service list cars: %w", err)
	}
	return cars, nil
}

func (s *CarService) Create(ctx context.Context, input domain.CreateCarInput) (domain.Car, error) {
	if err := input.Validate(); err != nil {
		return domain.Car{}, err
	}

	car, err := s.repo.Create(ctx, input)
	if err != nil {
		return domain.Car{}, fmt.Errorf("service create car: %w", err)
	}

	s.logger.Info("car created", slog.Int64("id", car.ID), slog.String("vin", car.VIN))
	return car, nil
}

func (s *CarService) Update(ctx context.Context, id int64, input domain.UpdateCarInput) (domain.Car, error) {
	if err := input.Validate(); err != nil {
		return domain.Car{}, err
	}

	car, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return domain.Car{}, fmt.Errorf("service update car: %w", err)
	}

	s.logger.Info("car updated", slog.Int64("id", car.ID))
	return car, nil
}

func (s *CarService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service delete car: %w", err)
	}
	s.logger.Info("car deleted", slog.Int64("id", id))
	return nil
}

type ProductionLineService struct {
	repo repository.ProductionLineRepository
}

func NewProductionLineService(repo repository.ProductionLineRepository) *ProductionLineService {
	return &ProductionLineService{repo: repo}
}

func (s *ProductionLineService) List(ctx context.Context) ([]domain.ProductionLine, error) {
	lines, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("service list production lines: %w", err)
	}
	return lines, nil
}
