package generator

import (
	"github.com/brianvoe/gofakeit/v7"
)

var categoryStringPersonAliases = map[string]map[string]func() string{
	"person":  traitsStringPerson,
	"persons": traitsStringPerson,
	"people":  traitsStringPerson,

	"user":  traitsStringPerson,
	"users": traitsStringPerson,

	"customer":  traitsStringPerson,
	"customers": traitsStringPerson,

	"client":  traitsStringPerson,
	"clients": traitsStringPerson,

	"employee":  traitsStringPerson,
	"employees": traitsStringPerson,

	"member":  traitsStringPerson,
	"members": traitsStringPerson,

	"contact":  traitsStringPerson,
	"contacts": traitsStringPerson,

	"author":  traitsStringPerson,
	"authors": traitsStringPerson,

	"staff": traitsStringPerson,
}

var traitsStringPerson = map[string]func() string{
	"name":          gofakeit.Name,
	"fullname":      gofakeit.Name,
	"firstname":     gofakeit.FirstName,
	"first":         gofakeit.FirstName,
	"givenname":     gofakeit.FirstName,
	"forename":      gofakeit.FirstName,
	"lastname":      gofakeit.LastName,
	"last":          gofakeit.LastName,
	"surname":       gofakeit.LastName,
	"familyname":    gofakeit.LastName,
	"middlename":    gofakeit.MiddleName,
	"middle":        gofakeit.MiddleName,
	"nameprefix":    gofakeit.NamePrefix,
	"username":      gofakeit.Username,
	"login":         gofakeit.Username,
	"nickname":      gofakeit.Username,
	"mobile":        gofakeit.Phone,
	"gender":        gofakeit.Gender,
	"sex":           gofakeit.Gender,
	"hobby":         gofakeit.Hobby,
	"bio":           gofakeit.Bio,
	"about":         gofakeit.Bio,
	"ethnicity":     gofakeit.Ethnicity,
	"job":           gofakeit.JobTitle,
	"jobtitle":      gofakeit.JobTitle,
	"occupation":    gofakeit.JobTitle,
	"joblevel":      gofakeit.JobLevel,
	"jobdescriptor": gofakeit.JobDescriptor,
	"company":       gofakeit.Company,

	"": gofakeit.Name, // fallback
}

var categoryNumberPersonAliases = map[string]map[string]func() float64{
	"person":  traitsNumberPerson,
	"persons": traitsNumberPerson,
	"people":  traitsNumberPerson,

	"user":  traitsNumberPerson,
	"users": traitsNumberPerson,

	"customer":  traitsNumberPerson,
	"customers": traitsNumberPerson,

	"client":  traitsNumberPerson,
	"clients": traitsNumberPerson,

	"employee":  traitsNumberPerson,
	"employees": traitsNumberPerson,

	"member":  traitsNumberPerson,
	"members": traitsNumberPerson,

	"contact":  traitsNumberPerson,
	"contacts": traitsNumberPerson,

	"author":  traitsNumberPerson,
	"authors": traitsNumberPerson,

	"staff": traitsNumberPerson,
}

var traitsNumberPerson = map[string]func() float64{
	"age": func() float64 {
		return float64(gofakeit.Age())
	},
}
