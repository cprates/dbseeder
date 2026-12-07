package generator_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cprates/dbseeder/config"
	"github.com/cprates/dbseeder/internal/generator"
)

func TestGofakeitF(t *testing.T) {
	f := generator.GofakeitF("number", []config.GofakeitFuncParam{
		{Name: "min", Value: "0"},
		{Name: "max", Value: "10"},
	})

	for range 100 {
		v, err := f()
		require.NoError(t, err)
		require.GreaterOrEqual(t, v, 0)
		require.LessOrEqual(t, v, 10)
	}
}
