package generator

import (
	"github.com/brianvoe/gofakeit/v7"
)

var categoryStringBeerAliases = map[string]map[string]func() string{
	"beer":  traitsStringBeer,
	"beers": traitsStringBeer,
}

var traitsStringBeer = map[string]func() string{
	"name":    gofakeit.BeerName,
	"hop":     gofakeit.BeerHop,
	"yeast":   gofakeit.BeerYeast,
	"malt":    gofakeit.BeerMalt,
	"style":   gofakeit.BeerStyle,
	"alcohol": gofakeit.BeerAlcohol,

	"": gofakeit.BeerName, // fallback
}

var categoryNumberBeerAliases = map[string]map[string]func() float64{
	"beer":  traitsNumberBeer,
	"beers": traitsNumberBeer,
}

var traitsNumberBeer = map[string]func() float64{
	"alcohol": func() float64 {
		vi := int64(gofakeit.Float64Range(2.0, 10.0) * 10)
		return float64(vi) / 10.0
	},
}
