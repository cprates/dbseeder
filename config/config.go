package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/brianvoe/gofakeit/v7"
	"go.yaml.in/yaml/v4"
)

type GofakeitFuncParam struct {
	// Name is the name of the function in the gofakeit package
	Name string `yaml:"name"`
	// Value of the parameter `Name` according to gofakeit documentation
	Value string `yaml:"value"`
}

// GofakeitFunc is used to lookup for a Gofakeit function
type GofakeitFunc struct {
	// Name is the Gofakeit function name
	Name string `yaml:"name"`
	// Params is the list of parameter to be passed to the gofakeit function `Name`
	Params []GofakeitFuncParam `yaml:"params"`
}

// Column holds a set of configurations for a specific column
type Column struct {
	Name     string        `yaml:"name"`
	Gofakeit *GofakeitFunc `yaml:"goFakeit"`
}

type Table struct {
	// Name is the name of the table this config targets
	Name string `yaml:"name"`
	// MaxRows overrides general MaxRows
	MaxRows int `yaml:"maxRows"`
	// MaxRetries overrides general MaxRetries
	MaxRetries int `yaml:"maxRetries"`
	// SQLFilter is an optional SQL query that adds extra constraints to the generated seed data on top of the
	// constraints from the schema itself, e.g.: express relationships with other tables with `JOIN`s or constrain
	// the generated values for a column with `column IN (1, 2, 3)`.
	// Check documentation for details and limitations.
	SQLFilter string `yaml:"sqlFilter"`
	// UseContextualData overrides general UseContextualData
	// Defaults to false
	UseContextualData *bool `yaml:"useContextualData"`
	// Columns is an optional list of configurations targeting specific columns of this table. Columns not in this
	// list are handled as usual
	Columns []Column `yaml:"columns"`
}

// Seeder is the set of configs for a DB seeder. An empty Seeder is a valid configuration with default values.
type Seeder struct {
	// LogLevel
	// 0: disabled
	// 1: enabled
	// Defaults to 0
	LogLevel int `yaml:"logLevel"`
	// Schema Tables are in. Defaults to "public" when not specified
	Schema string `yaml:"schema"`
	// MaxRows is the max. number of rows to seed a table with. The final result may be higher, e.g. a
	// a table referenced by other table foreign key, or lower, e.g.: tables with unique indexes and check constraints.
	// Defaults to 100
	MaxRows int `yaml:"maxRows"`
	// MaxRetries is the max. number of times a new row is regenerated after failing to satisfy a constraint. It is
	// applied per row so the maximum amount of retries seeding a table is MaxRows * MaxRetries.
	// Defaults to 3
	MaxRetries int `yaml:"maxRetries"`
	// SeedAll seeds all user DBs under Schema.
	// Defaults to true
	SeedAll *bool `yaml:"seedAll"`
	// UseContextualData generates contextual data based on table and column names.
	// Defaults to false
	UseContextualData bool `yaml:"useContextualData"`
	// Tables is the list of all tables to be seeded. If SeedAll is true, defining a table here overwrites the default
	// configuration.
	Tables []*Table `yaml:"tables"`
	// ExcludeTables is a list of table names to be excluded. Useful when SeedAll is set to true.
	ExcludeTables []string `yaml:"excludeTables"`
	// OutputPath is the path where to store the SQL script with the generated data. Set to 'stdout' to print to
	// stdout.
	// Defaults to seed.sql
	OutputPath string `yaml:"outputPath"`
	// DryRun generates the data without storing it in the DB when set to true.
	// Defaults to false
	DryRun bool `yaml:"dryRun"`
}

var (
	defaultConfig = Seeder{
		Schema:     "public",
		MaxRows:    100,
		MaxRetries: 3,
		OutputPath: "seed.sql",
	}
)

func Load(path string) (Seeder, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Seeder{}, fmt.Errorf("unable to read config file at %s: %w", path, err)
	}

	cfg := Seeder{}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return Seeder{}, fmt.Errorf("unable to parse config: %w", err)
	}

	err = cfg.Validate()
	if err != nil {
		return Seeder{}, err
	}

	return cfg, nil
}

func (s *Seeder) SeedAllTables() bool {
	if s.SeedAll == nil {
		return true
	}

	return *s.SeedAll
}

// AddDefaultTable add a new table to Tables with name into the list of configured tables.
func (s *Seeder) AddDefaultTable(name string) {
	cfg := &Table{Name: name}
	_ = cfg.Validate(s)
	s.Tables = append(s.Tables, cfg)
}

func (s *Seeder) GetTableCfgBySimpleName(name string) *Table {
	return s.GetTableCfg(s.Schema + "." + name)
}

func (s *Seeder) GetTableCfg(fqName string) *Table {
	for _, cfg := range s.Tables {
		if cfg.Name != fqName {
			continue
		}

		return cfg
	}

	return nil
}

// Validate validates config and sets default values.
func (s *Seeder) Validate() error {
	if s.Schema == "" {
		s.Schema = defaultConfig.Schema
	}

	if s.MaxRows == 0 {
		s.MaxRows = defaultConfig.MaxRows
	}
	if s.MaxRows < 0 {
		return errors.New("MaxRows must be >= 0")
	}

	if s.MaxRetries == 0 {
		s.MaxRetries = defaultConfig.MaxRetries
	}
	if s.MaxRetries < 0 {
		return errors.New("MaxRetries must be >= 0")
	}

	if s.OutputPath == "" {
		s.OutputPath = defaultConfig.OutputPath
	}

	if s.SeedAll == nil {
		b := true
		s.SeedAll = &b
	}

	for _, tableCfg := range s.Tables {
		if err := tableCfg.Validate(s); err != nil {
			return fmt.Errorf("table %s: %w", tableCfg.Name, err)
		}
	}

	for _, excludedTable := range s.ExcludeTables {
		for _, table := range s.Tables {
			if excludedTable == table.SimpleName() {
				return fmt.Errorf("table %s cannot be part of both seed and exclude lists", excludedTable)
			}
		}
	}

	return nil
}

func (t *Table) Validate(s *Seeder) error {
	if t.MaxRows == 0 {
		t.MaxRows = s.MaxRows
	}
	if t.MaxRows < 0 {
		return errors.New("MaxRows must be >= 0")
	}

	if t.MaxRetries == 0 {
		t.MaxRetries = s.MaxRetries
	}
	if t.MaxRetries < 0 {
		return errors.New("MaxRetries must be >= 0")
	}

	if t.UseContextualData == nil {
		t.UseContextualData = &s.UseContextualData
	}

	for _, col := range t.Columns {
		err := col.Validate()
		if err != nil {
			return fmt.Errorf("column %s: %w", col.Name, err)
		}
	}

	t.Name = s.Schema + "." + t.Name

	return nil
}

func (t *Table) SimpleName() string {
	parts := strings.Split(t.Name, ".")
	return parts[1]
}

func (t *Table) GetUseContextualData() bool {
	// t == nil is only to help with tests
	if t == nil || t.UseContextualData == nil {
		return false
	}

	return *t.UseContextualData
}

func (t *Table) GetColumnCfg(name string) *Column {
	if t == nil {
		return nil
	}

	for _, cfg := range t.Columns {
		if cfg.Name != name {
			continue
		}

		return &cfg
	}

	return nil
}

func (c Column) Validate() error {
	if c.Gofakeit != nil {
		fInfo := gofakeit.GetFuncLookup(c.Gofakeit.Name)
		if fInfo == nil {
			return fmt.Errorf("unable to find gofakeit function %q", c.Gofakeit.Name)
		}

		for _, fParam := range c.Gofakeit.Params {
			exists := false
			for _, fp := range fInfo.Params {
				if fParam.Name == fp.Field {
					exists = true
					break
				}
			}
			if !exists {
				return fmt.Errorf("parameter %q no supported by function %q", fParam.Name, c.Gofakeit.Name)
			}
		}
	}

	return nil
}
