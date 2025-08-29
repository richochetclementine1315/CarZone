package models

import (
	"errors"

	"github.com/google/uuid"
)

type Engine struct {
	EngineID       uuid.UUID `json:"engine_id"`
	Displacement   int64     `json:"displacement"`
	NumOfCylinders int64     `json:"num_of_cylinders"`
	CarRange       int64     `car_range`
}
type EngineRequest struct {
	Displacement   int64 `json:"displacement"`
	NumOfCylinders int64 `json:"num_of_cylinders"`
	CarRange       int64 `car_range`
}

func validateEngineRequest(EngineReq EngineRequest) error {
	if err := validateDisplacement(EngineReq.Displacement); err != nil {
		return err
	}
	if err := validateNumOfCylinders(EngineReq.NumOfCylinders); err != nil {
		return err
	}
	if err := validateCarRange(EngineReq.CarRange); err != nil {
		return err
	}
	return nil
}

func validateDisplacement(displacement int64) error {
	if displacement <= 0 {
		return errors.New("Displacement cannot be less than or equal to zero")
	}
	return nil
}
func validateNumOfCylinders(numOfCylinders int64) error {
	if numOfCylinders <= 0 {
		return errors.New("Number of cylinders cannot be less than or equal to zero")
	}
	return nil
}
func validateCarRange(carRange int64) error {
	if carRange <= 0 {
		return errors.New("Car range cannot be less than or equal to zero")
	}
	return nil
}
