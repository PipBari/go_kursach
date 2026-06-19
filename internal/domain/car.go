// Package domain contains business models and domain errors.
package domain

import (
	"errors"
	"time"
)

type ProductionLine struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Workshop  string    `json:"workshop"`
	CreatedAt time.Time `json:"created_at"`
}

type Car struct {
	ID               int64     `json:"id"`
	ProductionLineID int64     `json:"production_line_id"`
	Model            string    `json:"model"`
	BodyType         string    `json:"body_type"`
	EngineType       string    `json:"engine_type"`
	Color            string    `json:"color"`
	ManufactureYear  int       `json:"manufacture_year"`
	VIN              string    `json:"vin"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CreateCarInput struct {
	ProductionLineID int64  `json:"production_line_id"`
	Model            string `json:"model"`
	BodyType         string `json:"body_type"`
	EngineType       string `json:"engine_type"`
	Color            string `json:"color"`
	ManufactureYear  int    `json:"manufacture_year"`
	VIN              string `json:"vin"`
	Status           string `json:"status"`
}

func (c CreateCarInput) Validate() error {
	if c.ProductionLineID <= 0 {
		return ErrProductionLineRequired
	}
	if c.Model == "" {
		return ErrModelRequired
	}
	if c.VIN == "" {
		return ErrVINRequired
	}
	if c.ManufactureYear < 1937 {
		return ErrInvalidManufactureYear
	}
	return nil
}

type UpdateCarInput struct {
	ProductionLineID *int64  `json:"production_line_id,omitempty"`
	Model            *string `json:"model,omitempty"`
	BodyType         *string `json:"body_type,omitempty"`
	EngineType       *string `json:"engine_type,omitempty"`
	Color            *string `json:"color,omitempty"`
	ManufactureYear  *int    `json:"manufacture_year,omitempty"`
	VIN              *string `json:"vin,omitempty"`
	Status           *string `json:"status,omitempty"`
}

func (u UpdateCarInput) Validate() error {
	if u.ProductionLineID != nil && *u.ProductionLineID <= 0 {
		return ErrProductionLineRequired
	}
	if u.ManufactureYear != nil && *u.ManufactureYear < 1937 {
		return ErrInvalidManufactureYear
	}
	return nil
}

type CarFilter struct {
	Search string
	Status string
	Limit  int
	Offset int
}

var (
	ErrNotFound               = errors.New("car not found")
	ErrProductionLineNotFound = errors.New("production line not found")
	ErrDuplicateVIN           = errors.New("car with this VIN already exists")
	ErrProductionLineRequired = errors.New("production_line_id is required")
	ErrModelRequired          = errors.New("model is required")
	ErrVINRequired            = errors.New("vin is required")
	ErrInvalidManufactureYear = errors.New("manufacture_year is invalid")
)
