package generator

import (
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
)

var (
	categoryStringGenericAliases = map[string]map[string]func() string{
		"artist":         traitsStringArtist,
		"artistname":     traitsStringArtist,
		"city":           traitsStringCity,
		"country":        traitsStringCountry,
		"countrycode":    newFallbackStringTrait(gofakeit.CountryAbr),
		"email":          traitsStringEmail,
		"emails":         traitsStringEmail,
		"fax":            traitsStringPhone,
		"firstname":      newFallbackStringTrait(gofakeit.FirstName),
		"lastname":       newFallbackStringTrait(gofakeit.LastName),
		"electronicmail": traitsStringEmail,
		"emailaddress":   traitsStringEmail,
		"phone":          traitsStringPhone,
		"phoneaddress":   traitsStringPhone,
		"phonenumber":    traitsStringPhone,
		"street":         traitsStringStreet,
		"streetname":     traitsStringStreetName,
		"streetnumber":   traitsStringStreetNumber,
		"streetprefix":   traitsStringStreetPrefix,
		"streetsuffix":   traitsStringStreetSuffix,
		"telephone":      traitsStringPhone,
		// this may make sense where a column has a name uuid but the type is text
		"uuid":       newFallbackStringTrait(uuid.NewString),
		"postalcode": traitsStringPostcode,
		"postcode":   traitsStringPostcode,
	}

	categoryFloat64GenericAliases = map[string]map[string]func() float64{
		"latitude":  newFallbackFloat64Trait(gofakeit.Latitude),
		"longitude": newFallbackFloat64Trait(gofakeit.Longitude),
	}

	categoryTimestampGenericAliases = map[string]map[string]func() time.Time{
		"birthdate":   traitsTimestampBirthDate,
		"created":     traitsTimestampCreatedAt,
		"createdat":   traitsTimestampCreatedAt,
		"dob":         traitsTimestampBirthDate,
		"release":     traitsTimestampReleaseDate,
		"releasedate": traitsTimestampReleaseDate,
	}
)

var (
	traitsStringArtist = map[string]func() string{
		"name": gofakeit.Name,

		"": gofakeit.Name,
	}
	traitsStringCity         = newFallbackStringTrait(gofakeit.City)
	traitsStringCountry      = newFallbackStringTrait(gofakeit.Country)
	traitsStringEmail        = newFallbackStringTrait(gofakeit.Email)
	traitsStringPhone        = newFallbackStringTrait(gofakeit.Phone)
	traitsStringStreet       = newFallbackStringTrait(gofakeit.Street)
	traitsStringStreetName   = newFallbackStringTrait(gofakeit.StreetName)
	traitsStringStreetNumber = newFallbackStringTrait(gofakeit.StreetNumber)
	traitsStringStreetPrefix = newFallbackStringTrait(gofakeit.StreetPrefix)
	traitsStringStreetSuffix = newFallbackStringTrait(gofakeit.StreetSuffix)
	traitsStringPostcode     = newFallbackStringTrait(gofakeit.Zip)

	traitsTimestampCreatedAt   = map[string]func() time.Time{"": createdAt}
	traitsTimestampReleaseDate = map[string]func() time.Time{"": releaseDate}
	traitsTimestampBirthDate   = map[string]func() time.Time{"": birthDate}
)

func newFallbackStringTrait(f func() string) map[string]func() string {
	return map[string]func() string{"": f}
}

func newFallbackFloat64Trait(f func() float64) map[string]func() float64 {
	return map[string]func() float64{"": f}
}

func createdAt() time.Time {
	// this will make a 'created at' older than an 'updated at' column most of the time
	return time.Now().UTC().Add(-time.Second)
}

func releaseDate() time.Time {
	return gofakeit.GlobalFaker.DateRange(time.Date(1960, 0, 0, 0, 0, 0, 0, time.UTC), createdAt())
}

func birthDate() time.Time {
	return gofakeit.GlobalFaker.DateRange(time.Date(1926, 0, 0, 0, 0, 0, 0, time.UTC), createdAt())
}
