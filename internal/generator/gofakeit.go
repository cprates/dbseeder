package generator

import (
	"github.com/brianvoe/gofakeit/v7"

	"github.com/cprates/dbseeder/config"
)

// GofakeitF returns a generator function with the Gofakeit function name parameterised with paramsCfg.
// It panics if name is not a valid Gofakeit function.
func GofakeitF(name string, paramsCfg []config.GofakeitFuncParam) func() (any, error) {
	fInfo := gofakeit.GetFuncLookup(name)
	params := gofakeit.NewMapParams()
	for _, param := range paramsCfg {
		params.Add(param.Name, param.Value)
	}

	return func() (any, error) {
		return fInfo.Generate(gofakeit.GlobalFaker, params, fInfo)
	}
}
