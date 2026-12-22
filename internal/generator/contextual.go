package generator

import (
	"fmt"
	"reflect"
	"strings"
	"time"
	"unicode"
)

type BucketKey interface {
	float64 | string | time.Time
}

type bucket[C BucketKey] map[string]map[string]func() C

// NOTE: at this point I'm not sure if this is a mistake or not. With that said, the selection of a generator is
// driven by the type the caller wants because the goal is to generate a type to store in a typed column, in case of
// Postgres, or any other typed destination but, I do not want to create a category for every type because even though
// golang has just a few basic types (and here I'm not even counting pointers) that would be a pain for generators
// like day of the month, it fits in multiple types like int8, int4, int8, string, etc, and one would need to add the
// same generator to all types it can be generated to.
// Instead, I'm grouping all numbers into a `float64` bucket and it's up to the caller to handle the casts. I expect
// possible problems from generation of large int64 that exceed the integer representation of a float64 and from
// uint64. Rounding might also be problematic?
// For now, and for simplicity sake I'll keep it as is and as new categories are added we'll see if this is fit for
// purpose or is I need to re-write the whole thing.
var categoriesByType = map[reflect.Type]any{
	reflect.TypeFor[string]():    bucket[string]{},
	reflect.TypeFor[float64]():   bucket[float64]{},
	reflect.TypeFor[time.Time](): bucket[time.Time]{},
}

func init() {
	register(categoryStringAddressAliases)
	register(categoryStringAnimalAliases)
	register(categoryStringBeerAliases)
	register(categoryNumberBeerAliases)
	register(categoryStringCarAliases)
	register(categoryStringMusicAliases)
	register(categoryStringPersonAliases)
	register(categoryNumberPersonAliases)
	register(categoryStringGenericAliases)
	register(categoryTimestampGenericAliases)
}

// RegisterTest must be used for tests only.
func RegisterTest[C BucketKey](aliases map[string]map[string]func() C) {
	register(aliases)
}

func add[C BucketKey](cat, trait string, fn func() C) {
	b := categoriesByType[reflect.TypeFor[C]()].(bucket[C])
	traits, ok := b[cat]
	if !ok {
		traits = map[string]func() C{}
		b[cat] = traits
	}
	if _, exists := traits[trait]; exists {
		panic(fmt.Errorf("category %s trait %q is duplicate", cat, trait))
	}
	traits[trait] = fn
}

func register[C BucketKey](aliases map[string]map[string]func() C) {
	for alias, traits := range aliases {
		for trait, fn := range traits {
			add(alias, trait, fn)
		}
	}
}

func Lookup[C BucketKey](table, column string) func() C {
	b := categoriesByType[reflect.TypeFor[C]()].(bucket[C])
	tableKW := parseKeyword(table)
	columnKW := parseKeyword(column)
	traits := lookupTraits(b, tableKW)
	if traits == nil {
		if len(columnKW.tokens) > 0 {
			f := Lookup[C](columnKW.tokens[0], strings.Join(columnKW.tokens[1:], "_"))
			if f != nil {
				return f
			}
		}

		traits = lookupTraits(b, columnKW)
		if traits == nil {
			return nil
		}
		if fallback, ok := traits[""]; ok {
			return fallback
		}

		return nil
	}

	f := lookupGenerator(columnKW, traits)
	if f == nil {
		// found a category but not a trait. Lookup the generic traits
		traits = lookupTraits(b, columnKW)
		if traits == nil {
			return nil
		}
		if fallback, ok := traits[""]; ok {
			return fallback
		}

		return nil
	}

	return f
}

func lookupTraits[C BucketKey](b bucket[C], kw keyword) map[string]func() C {
	if traits, ok := b[kw.flat]; ok {
		return traits
	}
	for _, token := range kw.tokens {
		if traits, ok := b[token]; ok {
			return traits
		}
	}

	return nil
}

func lookupGenerator[C any](kw keyword, traits map[string]func() C) func() C {
	if gen, ok := traits[kw.flat]; ok {
		return gen
	}
	for _, token := range kw.tokens {
		if gen, ok := traits[token]; ok {
			return gen
		}
	}

	return nil
}

type keyword struct {
	// with removed '_', '-', ' ', '.', '/' if any
	flat   string
	tokens []string
}

func parseKeyword(value string) keyword {
	// split casing changes with ' '
	var b strings.Builder
	runes := []rune(value)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			if unicode.IsLower(prev) || unicode.IsDigit(prev) {
				b.WriteByte(' ')
			}
		}
		b.WriteRune(r)
	}

	parts := strings.FieldsFunc(b.String(), func(r rune) bool {
		return r == '_' || r == '-' || r == ' ' || r == '.' || r == '/'
	})
	tokens := make([]string, 0, len(parts))
	var flat strings.Builder
	for _, part := range parts {
		part = strings.ToLower(part)
		if part != "" {
			tokens = append(tokens, part)
			flat.WriteString(part)
		}
	}

	return keyword{flat: flat.String(), tokens: tokens}
}
