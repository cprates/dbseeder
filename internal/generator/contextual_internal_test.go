package generator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseKeyword(t *testing.T) {
	testsSet := []struct {
		description string
		input       string
		expect      keyword
	}{
		{
			description: "separator _",
			input:       "created_at",
			expect:      keyword{flat: "createdat", tokens: []string{"created", "at"}},
		},
		{
			description: "separator /",
			input:       "created/at",
			expect:      keyword{flat: "createdat", tokens: []string{"created", "at"}},
		},
		{
			description: "separator  ",
			input:       "created at",
			expect:      keyword{flat: "createdat", tokens: []string{"created", "at"}},
		},
		{
			description: "separator .",
			input:       "created.at",
			expect:      keyword{flat: "createdat", tokens: []string{"created", "at"}},
		},
		{
			description: "separator -",
			input:       "created-at",
			expect:      keyword{flat: "createdat", tokens: []string{"created", "at"}},
		},
		{
			description: "multiple separators",
			input:       "created-at-this-point",
			expect:      keyword{flat: "createdatthispoint", tokens: []string{"created", "at", "this", "point"}},
		},
		{
			description: "no separators",
			input:       "createdat",
			expect:      keyword{flat: "createdat", tokens: []string{"createdat"}},
		},
	}

	for _, test := range testsSet {
		t.Run(test.description, func(t *testing.T) {
			kw := parseKeyword(test.input)
			require.Equal(t, test.expect, kw)
		})
	}
}
