package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfig(t *testing.T) {
	t.Parallel()

	testsSet := []struct {
		description string
		input       Seeder
		expectCfg   Seeder
		expectErr   string
	}{
		{
			description: "no configured tables succeed",
			input:       Seeder{},
			expectCfg: Seeder{
				Schema:            defaultConfig.Schema,
				MaxRows:           defaultConfig.MaxRows,
				MaxRetries:        defaultConfig.MaxRetries,
				SeedAll:           new(true),
				UseContextualData: new(true),
			},
		},
		{
			description: "validates tables",
			input: Seeder{
				Schema: "public",
				Tables: []*Table{{Name: "t1", MaxRows: -1}},
			},
			expectErr: "table t1: MaxRows must be >= 0",
		},
		{
			description: "default values are correct",
			input: Seeder{
				Tables: []*Table{{Name: "t1"}},
			},
			expectCfg: Seeder{
				Schema:            defaultConfig.Schema,
				MaxRows:           defaultConfig.MaxRows,
				MaxRetries:        defaultConfig.MaxRetries,
				SeedAll:           new(true),
				UseContextualData: new(true),
				Tables: []*Table{{
					Name:              "public.t1",
					MaxRows:           defaultConfig.MaxRows,
					MaxRetries:        defaultConfig.MaxRetries,
					UseContextualData: new(true),
				}},
			},
		},
		{
			description: "same table name in both seed and exclude lists fails validation",
			input: Seeder{
				Schema:        "public",
				Tables:        []*Table{{Name: "t1"}},
				ExcludeTables: []string{"t0", "t1"},
			},
			expectErr: "table t1 cannot be part of both seed and exclude lists",
		},
	}
	for _, test := range testsSet {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()

			err := test.input.Validate()
			if test.expectErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), test.expectErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.expectCfg, test.input)
		})
	}
}

func TestTableConfig(t *testing.T) {
	t.Parallel()

	testsSet := []struct {
		description string
		input       Table
		expectCfg   Table
		expectErr   string
	}{
		{
			description: "invalid MaxRows errors",
			input:       Table{Name: "table1", MaxRows: -1},
			expectErr:   "MaxRows must be >= 0",
		},
		{
			description: "invalid MaxRetries errors",
			input:       Table{Name: "table1", MaxRetries: -1},
			expectErr:   "MaxRetries must be >= 0",
		},
		{
			description: "validates columns",
			input: Table{
				Name: "table1",
				Columns: []Column{
					{
						Name: "c1",
						Gofakeit: &GofakeitFunc{
							Name: "do not exist",
						},
					},
				},
			},
			expectErr: `column c1: unable to find gofakeit function "do not exist"`,
		},
		{
			description: "no defaults when values are provided",
			input: Table{
				Name:       "table1",
				MaxRows:    1,
				MaxRetries: 2,
			},
			expectCfg: Table{
				Name:              "public.table1",
				MaxRows:           1,
				MaxRetries:        2,
				UseContextualData: new(false),
			},
		},
	}
	cfg := &Seeder{
		Schema:     "public",
		MaxRows:    defaultConfig.MaxRows,
		MaxRetries: defaultConfig.MaxRetries,
	}
	for _, test := range testsSet {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()

			err := test.input.Validate(cfg)
			if test.expectErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), test.expectErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.expectCfg, test.input)
		})
	}
}

func TestSeedAllTables(t *testing.T) {
	t.Parallel()

	t.Run("nil SeedAll defaults to true", func(t *testing.T) {
		s := &Seeder{Tables: []*Table{{}}}
		require.True(t, s.SeedAllTables())
	})

	t.Run("false SeedAll returns false", func(t *testing.T) {
		bSeedAll := false
		s := &Seeder{SeedAll: &bSeedAll}
		require.NoError(t, s.Validate())
		require.False(t, s.SeedAllTables())
	})

	t.Run("true SeedAll returns true", func(t *testing.T) {
		bSeedAll := true
		s := &Seeder{SeedAll: &bSeedAll}
		require.NoError(t, s.Validate())
		require.True(t, s.SeedAllTables())
	})
}

func TestUseContextualData(t *testing.T) {
	t.Parallel()

	t.Run("nil global UseContextualData defaults tables to false", func(t *testing.T) {
		s := &Seeder{Tables: []*Table{{}}}
		require.NoError(t, s.Validate())
		require.False(t, *s.Tables[0].UseContextualData)
	})

	t.Run("false global UseContextualData defaults tables to false", func(t *testing.T) {
		s := &Seeder{UseContextualData: new(false), Tables: []*Table{{}}}
		require.NoError(t, s.Validate())
		require.False(t, *s.Tables[0].UseContextualData)
	})

	t.Run("true global UseContextualData defaults tables to true", func(t *testing.T) {
		s := &Seeder{UseContextualData: new(true), Tables: []*Table{{}}}
		require.NoError(t, s.Validate())
		require.True(t, *s.Tables[0].UseContextualData)
	})

	t.Run("tables UseContextualData are not overridden by global when set", func(t *testing.T) {
		s := &Seeder{UseContextualData: new(true), Tables: []*Table{{UseContextualData: new(false)}}}
		require.NoError(t, s.Validate())
		require.False(t, *s.Tables[0].UseContextualData)
	})
}

func TestSimpleName(t *testing.T) {
	t.Parallel()

	tbl := &Table{Name: "schema.name"}
	require.Equal(t, "name", tbl.SimpleName())
}

func TestGetTableCfg(t *testing.T) {
	t.Parallel()

	cdr := &Seeder{Tables: []*Table{
		{Name: "schema.name1"},
		{Name: "schema.name2"},
	}}
	require.Nil(t, cdr.GetTableCfg("schema.namex"))
	require.Equal(t, &Table{Name: "schema.name1"}, cdr.GetTableCfg("schema.name1"))
	require.Equal(t, &Table{Name: "schema.name2"}, cdr.GetTableCfg("schema.name2"))
}

func TestGetTableCfgBySimpleName(t *testing.T) {
	t.Parallel()

	cdr := &Seeder{
		Schema: "schema",
		Tables: []*Table{
			{Name: "schema.name1"},
			{Name: "schema.name2"},
		},
	}
	require.Equal(t, &Table{Name: "schema.name1"}, cdr.GetTableCfgBySimpleName("name1"))
	require.Equal(t, &Table{Name: "schema.name2"}, cdr.GetTableCfgBySimpleName("name2"))
}

func TestAddDefaultTable(t *testing.T) {
	t.Parallel()

	cdr := &Seeder{}
	require.NoError(t, cdr.Validate())
	cdr.AddDefaultTable("table1")
	cfg := cdr.GetTableCfg("public.table1")
	expectCfg := &Table{
		Name:              "public.table1",
		MaxRows:           defaultConfig.MaxRows,
		MaxRetries:        defaultConfig.MaxRetries,
		UseContextualData: new(false),
	}
	require.Equal(t, expectCfg, cfg)
}

func TestGetUseContextualData(t *testing.T) {
	t.Parallel()

	t.Run("nil table defaults to false", func(t *testing.T) {
		table := &Table{}
		require.False(t, table.GetUseContextualData())
	})

	t.Run("nil UseContextualData defaults to false", func(t *testing.T) {
		table := &Table{}
		require.False(t, table.GetUseContextualData())
	})

	t.Run("Returns false when set to false", func(t *testing.T) {
		table := &Table{UseContextualData: new(false)}
		require.False(t, table.GetUseContextualData())
	})

	t.Run("Returns true when set to true", func(t *testing.T) {
		table := &Table{UseContextualData: new(true)}
		require.True(t, table.GetUseContextualData())
	})
}

func TestColumnValidate(t *testing.T) {
	t.Parallel()

	testsSet := []struct {
		description string
		input       Column
		expectErr   string
	}{
		{
			description: "empty list of valid",
		},
		{
			description: "unknown function errors",
			input: Column{
				Name: "c1",
				Gofakeit: &GofakeitFunc{
					Name: "do not exist",
				},
			},
			expectErr: `unable to find gofakeit function "do not exist"`,
		},
		{
			description: "unknown function param",
			input: Column{
				Name: "c1",
				Gofakeit: &GofakeitFunc{
					Name: "number",
					Params: []GofakeitFuncParam{{
						Name: "do not exist",
					}},
				},
			},
			expectErr: `parameter "do not exist" no supported by function "number"`,
		},
		{
			description: "existing function with existing params works",
			input: Column{
				Name: "c1",
				Gofakeit: &GofakeitFunc{
					Name: "number",
					Params: []GofakeitFuncParam{
						{
							Name:  "min",
							Value: "0",
						},
						{
							Name:  "max",
							Value: "1",
						},
					},
				},
			},
		},
	}
	for _, test := range testsSet {
		t.Run(test.description, func(t *testing.T) {
			t.Parallel()

			err := test.input.Validate()
			if test.expectErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), test.expectErr)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestGetColumnCfg(t *testing.T) {
	t.Parallel()

	tableCfg := &Table{Columns: []Column{
		{Name: "col1"},
		{Name: "col2"},
	}}
	require.Nil(t, tableCfg.GetColumnCfg("colx"))
	require.Equal(t, &Column{Name: "col2"}, tableCfg.GetColumnCfg("col2"))
}
