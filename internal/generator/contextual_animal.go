package generator

import (
	"github.com/brianvoe/gofakeit/v7"
)

var categoryStringAnimalAliases = map[string]map[string]func() string{
	"animal":  traitsStringAnimal,
	"animals": traitsStringAnimal,
	"pet":     traitsStringAnimal,
	"pets":    traitsStringAnimal,

	"dog":  traitsStringDog,
	"dogs": traitsStringDog,

	"cat":  traitsStringCat,
	"cats": traitsStringCat,

	"bird":  traitsStringBird,
	"birds": traitsStringBird,
}

var traitsStringAnimal = map[string]func() string{
	"name": gofakeit.Animal,
	"pet":  gofakeit.PetName,
	"type": gofakeit.AnimalType,

	"": gofakeit.Animal,
}

var traitsStringDog = map[string]func() string{
	"name": gofakeit.PetName,

	"": gofakeit.Dog,
}

var traitsStringCat = map[string]func() string{
	"name": gofakeit.PetName,

	"": gofakeit.Cat,
}

var traitsStringBird = map[string]func() string{
	"name": gofakeit.PetName,

	"": gofakeit.Bird,
}
