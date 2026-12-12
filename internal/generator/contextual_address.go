package generator

import (
	"github.com/brianvoe/gofakeit/v7"
)

var (
	categoryStringAddressAliases = map[string]map[string]func() string{
		"address":   traitsStringAddress,
		"addresses": traitsStringAddress,
	}
)

// Other traits like street are part of the generic traits list
var traitsStringAddress = map[string]func() string{
	"state": gofakeit.State,
	"zip":   gofakeit.Zip,

	"": gofakeit.Street,
}
