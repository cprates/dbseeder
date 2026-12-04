package generator

import (
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/google/uuid"
)

var (
	categoryStringGenericAliases = map[string]map[string]func() string{
		// this may make sense where a column has a name uuid but the type is text
		"uuid":           newFallbackStringTrait(uuid.NewString),
		"email":          traitsStringEmail,
		"emails":         traitsStringEmail,
		"emailaddress":   traitsStringEmail,
		"electronicmail": traitsStringEmail,
		"phone":          traitsStringPhone,
		"phoneaddress":   traitsStringPhone,
		"phonenumber":    traitsStringPhone,
		"countrycode":    newFallbackStringTrait(gofakeit.CountryAbr),
	}

	categoryTimestampGenericAliases = map[string]map[string]func() time.Time{
		"created":   traitsTimestampCreatedAt,
		"createdat": traitsTimestampCreatedAt,
	}
)

var (
	traitsStringEmail        = newFallbackStringTrait(gofakeit.Email)
	traitsStringPhone        = newFallbackStringTrait(gofakeit.Phone)
	traitsTimestampCreatedAt = map[string]func() time.Time{"": createdAt}
)

func newFallbackStringTrait(f func() string) map[string]func() string {
	return map[string]func() string{"": f}
}

func createdAt() time.Time {
	// this will make a 'created at' older than an 'updated at' column most of the time
	return time.Now().UTC().Add(-time.Second)
}
