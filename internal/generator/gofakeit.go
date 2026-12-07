package generator

import (
	"github.com/brianvoe/gofakeit/v7"

	"github.com/cprates/dbseeder/config"
)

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
