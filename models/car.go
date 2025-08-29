package models

import (
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Car struct {
	ID        uuid.UUID `json: "id"`
	Name      string    `json: "name"`
	Year      string    `json: "year"`
	Brand     string    `json: "brand"`
	FuelType  string    `json: "fuelType"`
	Engine    Engine    `json: "engine"`
	Price     float64   `json: "price"`
	createdAt time.Time `json: "created_at"`
	updatedAt time.Time `json: "updated_at"`
}

// writting validations on request body of car
type CarRequest struct {
	Name     string  `json: "name"`
	Year     string  `json: "year"`
	Brand    string  `json: "brand"`
	FuelType string  `json: "fuelType"`
	Engine   Engine  `json: "engine"`
	Price    float64 `json: "price"`
}

// parent function for validating all fields
func ValidateRequest(carReq CarRequest) error {
	if err := validateName(carReq.Name); err != nil {
		return err
	}
	if err := validateYear(carReq.Year); err != nil {
		return err
	}
	if err := validateBrand(carReq.Brand); err != nil {
		return err
	}
	if err := validateFuelType(carReq.FuelType); err != nil {
		return err
	}
	if err := validateEngine(carReq.Engine); err != nil {
		return err
	}
	if err := validatePrice(carReq.Price); err != nil {
		return err
	}
	return nil
}

// creating validations
func validateName(name string) error {
	if name == "" {
		return errors.New("Name cannot be empty")
	}
	return nil
}

// validation for year
func validateYear(year string) error {
	if year == "" {
		return errors.New("Year cannot be empty")
	}
	// converting string to int
	_, err := strconv.Atoi(year)
	if err != nil {
		return errors.New("Year must be a valid number")
	}
	currentYear := time.Now().Year()
	yearInt, _ := strconv.Atoi(year)
	if yearInt < 1886 || yearInt > currentYear {
		return errors.New("year must be between 1886 and current year")
	}
	return nil
}

// validation for brand
func validateBrand(brand string) error {
	if brand == "" {
		return errors.New("Brand cannot be empty")
	}

	return nil
}
func validateFuelType(fuelType string) error {
	// creating a predefined slice that contains valid fuel types
	validateFuelTypes := []string{"Petrol", "Diesel", "Electric", "Hybrid"}
	for _, validType := range validateFuelTypes {
		if fuelType == validType {
			return nil
		}

	}
	return errors.New("Invalid fuel type. Valid types are: Petrol, Diesel, Electric, Hybrid")
}
func validateEngine(engine Engine) error {
	if engine.EngineID == uuid.Nil {
		return errors.New("Engine ID cannot be empty")
	}
	if engine.Displacement <= 0 {
		return errors.New("Displacement must be a positive number")
	}
	if engine.NumOfCylinders <= 0 {
		return errors.New("Number of cylinders must be a positive number")
	}
	if engine.CarRange <= 0 {
		return errors.New("Car range must be a positive number")
	}
	return nil

}

func validatePrice(price float64) error {
	if price <= 0 {
		return errors.New("Price must be a positive number")
	}
	return nil
}
