package generator_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7/data"
	"github.com/stretchr/testify/require"

	"github.com/cprates/dbseeder/internal/generator"
)

func TestLookup(t *testing.T) {
	t.Run("tests that table and columns names lead to the right generator", func(t *testing.T) {
		genF := generator.Lookup[string]("beer", "hop")
		require.NotNil(t, genF)
		require.Contains(t, data.Beer["hop"], genF())
	})

	t.Run("tests that the fallback works if a column is named after a known category", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "beer")
		require.NotNil(t, genF)
		require.Contains(t, data.Beer["name"], genF())
	})

	t.Run("tests that table match without column match returns no generator", func(t *testing.T) {
		genF := generator.Lookup[string]("beer", "qwerty")
		require.Nil(t, genF)
	})

	t.Run("tests that composed names work 1", func(t *testing.T) {
		genF := generator.Lookup[string]("beer_names", "hop")
		require.NotNil(t, genF)
		require.Contains(t, data.Beer["hop"], genF())
	})

	t.Run("tests that composed names work 2", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "beer_name")
		require.NotNil(t, genF)
		require.Contains(t, data.Beer["name"], genF())
	})

	t.Run("tests that composed names work 3", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "beer_hop")
		require.NotNil(t, genF)
		require.Contains(t, data.Beer["hop"], genF())
	})

	t.Run("tests that composed names work 4", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "beer_hop_qwerty")
		require.NotNil(t, genF)
		require.Contains(t, data.Beer["hop"], genF())
	})

	t.Run("tests that the same context can generate more than one type - string", func(t *testing.T) {
		genF := generator.Lookup[string]("beer", "alcohol")
		require.NotNil(t, genF)
		require.Contains(t, genF(), "%")
	})

	t.Run("tests that the same context can generate more than one type - float64", func(t *testing.T) {
		genF := generator.Lookup[float64]("beer", "alcohol")
		require.NotNil(t, genF)
		require.GreaterOrEqual(t, genF(), 2.0)
		require.LessOrEqual(t, genF(), 10.0)
	})

	t.Run("tests that person table and column names lead to the right generator", func(t *testing.T) {
		genF := generator.Lookup[string]("users", "first_name")
		require.NotNil(t, genF)
		require.Contains(t, data.Person["first"], genF())
	})

	t.Run("tests that customer aliases generate person last names", func(t *testing.T) {
		genF := generator.Lookup[string]("customers", "last_name")
		require.NotNil(t, genF)
		require.Contains(t, data.Person["last"], genF())
	})

	t.Run("tests that the person fallback works if a column is named after a known category", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "user")
		require.NotNil(t, genF)
		name := genF()
		require.Contains(t, name, " ")
	})

	t.Run("tests that composed person names work", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "person_firstname")
		require.NotNil(t, genF)
		require.Contains(t, data.Person["first"], genF())
	})

	t.Run("tests that person age can generate more than one type - float64", func(t *testing.T) {
		genF := generator.Lookup[float64]("employees", "age")
		require.NotNil(t, genF)
		require.GreaterOrEqual(t, genF(), 0.0)
		require.LessOrEqual(t, genF(), 100.0)
	})

	t.Run("tests that generic categories work", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "phone")
		require.NotNil(t, genF)
		require.IsType(t, "", genF())
	})

	t.Run("tests fallback to generic categories if column is not a trait in matched category", func(t *testing.T) {
		genF := generator.Lookup[string]("customer", "country")
		require.NotNil(t, genF)
		require.Contains(t, data.Address["country"], genF())
	})

	t.Run("tests that unknown context returns no generator", func(t *testing.T) {
		genF := generator.Lookup[string]("qwerty", "ytrewq")
		require.Nil(t, genF)
	})
}
