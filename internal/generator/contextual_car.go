package generator

import (
	"github.com/brianvoe/gofakeit/v7"
)

var categoryStringCarAliases = map[string]map[string]func() string{
	"car":  traitsStringCar,
	"cars": traitsStringCar,
}

var traitsStringCar = map[string]func() string{
	"type":             gofakeit.CarType,
	"fueltype":         gofakeit.CarFuelType,
	"transmissiontype": gofakeit.CarTransmissionType,
	"maker":            gofakeit.CarMaker,
	"model":            gofakeit.CarModel,

	"": gofakeit.CarMaker,
}
