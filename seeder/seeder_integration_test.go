//go:build integration_tests

package seeder_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/cprates/dbseeder/config"
	"github.com/cprates/dbseeder/seeder"
)

type Test func(t *testing.T, testName string, db *sqlx.DB)

const (
	TestsSchema = "public"
)

func testINOperand(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    c1 text
);`, "$name", parentName1))

	nRows := 1000
	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables: []*config.Table{{
			Name:      parentName1,
			SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE c1 IN ('a', 'b', 'c')", parentName1),
		}},
	}

	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testSingleColPK(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id text PRIMARY KEY,
    c1 numeric
);`, "$name", parentName1))

	nRows := 1000

	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables:  []*config.Table{{Name: parentName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testMultipleColPK(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer,
    c1 numeric,
    c2 text,
    PRIMARY KEY (c1, c2)
);`, "$name", parentName1))

	nRows := 10000

	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables:  []*config.Table{{Name: parentName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testSingleColFK(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	exec(t, db, fmt.Sprintf(`
DROP TABLE IF EXISTS %s;
DROP TABLE IF EXISTS %s;
CREATE TABLE %s (
    id text PRIMARY KEY,
    c1 text
);

CREATE TABLE %s (
    id text PRIMARY KEY,
    c1 text REFERENCES %s (id)
);`, parentName1, childName1, childName1, parentName1, childName1))

	nRows := 10000
	nRetries := 15
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables:     []*config.Table{{Name: parentName1}, {Name: childName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testMultiColFK(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	exec(t, db, fmt.Sprintf(`
DROP TABLE IF EXISTS %s;
DROP TABLE IF EXISTS %s;
CREATE TABLE %s (
    c1 uuid NOT NULL,
    id uuid NOT NULL,
    PRIMARY KEY (id, c1)
);

CREATE TABLE %s (
    id uuid NOT NULL PRIMARY KEY,
    childc1 uuid NOT NULL,
    childid uuid NOT NULL,
    FOREIGN KEY (childc1, childid) REFERENCES %s(c1, id)
);`, parentName1, childName1, childName1, parentName1, childName1))

	nRows := 100
	nRetries := 10
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables:     []*config.Table{{Name: parentName1}, {Name: childName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testImplicitMultiColFK(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	exec(t, db, fmt.Sprintf(`
DROP TABLE IF EXISTS %s;
DROP TABLE IF EXISTS %s;
CREATE TABLE %s (
    c1 uuid NOT NULL,
    id uuid NOT NULL,
    PRIMARY KEY (id, c1)
);

CREATE TABLE %s (
    id uuid NOT NULL PRIMARY KEY,
    childc1 uuid NOT NULL,
    childid uuid NOT NULL,
    FOREIGN KEY (childc1, childid) REFERENCES %s
);`, parentName1, childName1, childName1, parentName1, childName1))

	nRows := 100
	nRetries := 10

	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables:     []*config.Table{{Name: parentName1}, {Name: childName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testMultiColFKNotOrdered(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	exec(t, db, fmt.Sprintf(`
DROP TABLE IF EXISTS %s;
DROP TABLE IF EXISTS %s;
CREATE TABLE %s (
    id text NOT NULL,
    c1 text NOT NULL,
    PRIMARY KEY (id, c1)
);

CREATE TABLE %s (
    idpk text NOT NULL PRIMARY KEY,
    c1 text NOT NULL,
    id text NOT NULL,
    FOREIGN KEY (c1, id) REFERENCES %s(c1, id)
);`, parentName1, childName1, childName1, parentName1, childName1))

	nRows := 100
	nRetries := 10
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables:     []*config.Table{{Name: parentName1}, {Name: childName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testRowsAreLimitedByFKs(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	count := 0
	parentNRows := 10
	childNRows := 4
	nRetries := 10
	for range 10 {
		exec(t, db, fmt.Sprintf(`
DROP TABLE IF EXISTS %s;
DROP TABLE IF EXISTS %s;
CREATE TABLE %s (
    id int4 PRIMARY KEY CHECK (id = '0' OR id = '1' OR id = '2' OR id = '3'),
    c1 text
);

CREATE TABLE %s (
    id text PRIMARY KEY,
    c1 int4 REFERENCES %s (id)
);`, parentName1, childName1, childName1, parentName1, childName1))

		cfg := config.Seeder{
			MaxRows:    parentNRows,
			MaxRetries: nRetries,
			SeedAll:    new(false),
			Tables: []*config.Table{
				{Name: parentName1},
				{
					Name:    childName1,
					MaxRows: childNRows,
				},
			},
		}

		err := cfg.Validate()
		require.NoError(t, err)
		sd := seeder.New(cfg, seeder.NewPostgres(db.DB, cfg))
		err = sd.Seed(context.Background())
		require.NoError(t, err)
		rows := struct {
			Count int64 `db:"count"`
		}{}
		q := fmt.Sprintf(`SELECT COUNT(*) as count FROM %s`, parentName1)
		err = db.Get(&rows, q)
		require.NoError(t, err)
		count += int(rows.Count)
	}
	// test relies on random data we have no control on so, run the test a few times and in the end we must have at
	// least one row in the parent table
	require.Greater(t, count, 0)
}

func testMultiColAndMultipleFKsSharingColumn(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	parentName2 := genParentTableName(testName, "2")
	childName1 := genChildTableName(testName, "1")
	childName2 := genChildTableName(testName, "2")

	q := `
DROP TABLE IF EXISTS $parent1;
DROP TABLE IF EXISTS $parent2;
DROP TABLE IF EXISTS $child1;
DROP TABLE IF EXISTS $child2;
CREATE TABLE $child1 (
    id integer,
    c1 text,
    c2 integer,
    PRIMARY KEY (id, c1)
);
CREATE TABLE $child2 (
    id integer,
    c1 numeric(10, 5),
    PRIMARY KEY (id, c1)
);

CREATE TABLE $parent1 (
    id text PRIMARY KEY,
    c1 integer,
    c2 text,
	c3 numeric(10, 5),
    FOREIGN KEY (c1, c2) REFERENCES $child1 (id, c1),
	FOREIGN KEY (c1, c3) REFERENCES $child2 (id, c1)
);

CREATE TABLE $parent2 (
    c1 integer,
    c2 text,
    FOREIGN KEY (c1, c2) REFERENCES $child1 (id, c1)
);
`
	q = strings.ReplaceAll(q, "$parent1", parentName1)
	q = strings.ReplaceAll(q, "$parent2", parentName2)
	q = strings.ReplaceAll(q, "$child1", childName1)
	q = strings.ReplaceAll(q, "$child2", childName2)
	exec(t, db, q)

	nRows := 100
	nRetries := 20
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),

		Tables: []*config.Table{
			{Name: parentName1},
			{Name: parentName2},
			{Name: childName1},
			{Name: childName2},
		},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testComposedPKIsAlsoFKs(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")
	childName2 := genChildTableName(testName, "2")

	q := `
DROP TABLE IF EXISTS $parent1;
DROP TABLE IF EXISTS $child1;
DROP TABLE IF EXISTS $child2;
CREATE TABLE $child1 (
    id text PRIMARY KEY,
    c1 text
);

CREATE TABLE $child2 (
    id text PRIMARY KEY,
    c1 text
);

CREATE TABLE $parent1 (
    id text REFERENCES $child1,
    c1 text REFERENCES $child2,
    c2 text,
    PRIMARY KEY (id, c1)
);
`
	q = strings.ReplaceAll(q, "$parent1", parentName1)
	q = strings.ReplaceAll(q, "$child1", childName1)
	q = strings.ReplaceAll(q, "$child2", childName2)
	exec(t, db, q)

	nRows := 1000
	nRetries := 10
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables: []*config.Table{
			{Name: parentName1},
			{Name: childName1},
			{Name: childName2},
		},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testSelfRefTable(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	q := `
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer,
    c1 integer,
    c2 integer,
    c3 integer,
    PRIMARY KEY (id, c1),
    FOREIGN KEY (c2, c3) REFERENCES $name (id, c1)
);
`
	q = strings.ReplaceAll(q, "$name", parentName1)
	exec(t, db, q)

	nRows := 100
	nRetries := 10
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables:     []*config.Table{{Name: parentName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testUniqueIndexOnDateType(t *testing.T, testName string, db *sqlx.DB) {
	// tests that type 'Date' generates a correct value 'yyyy/mm/dd' and is processed correctly when used as unique
	// index.
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")
	q := `
DROP TABLE IF EXISTS $parent1;
DROP TABLE IF EXISTS $child1;
CREATE TABLE $child1 (
    id date NOT NULL
);
CREATE UNIQUE INDEX PsqlUniqueIndex_testUniqueIndexOnDateType_idx1 ON $child1 (id);

CREATE TABLE $parent1 (
    id text,
    c1 date REFERENCES $child1 (id)
);
`
	q = strings.ReplaceAll(q, "$parent1", parentName1)
	q = strings.ReplaceAll(q, "$child1", childName1)
	exec(t, db, q)

	nRows := 100
	nRetries := 100
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables: []*config.Table{
			{Name: parentName1},
			{Name: childName1},
		},
	}
	seedTableTest(t, db, cfg, parentName1, 1)
}

func testUniqueIndex(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer,
    c1 text,
    c2 text
);

CREATE UNIQUE INDEX PsqlUniqueIndex_idx1 ON $name (id);
CREATE UNIQUE INDEX PsqlUniqueIndex_idx2 ON $name (id, c1);`, "$name", parentName1))

	nRows := 1000
	// needs more than the default 3 because of the constraints
	nRetries := 20
	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables: []*config.Table{{
			Name:       parentName1,
			MaxRetries: nRetries,
		}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testPartialUniqueIndex(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer,
    c1 text,
    c2 bool
);

CREATE UNIQUE INDEX PartialUniqueIndex_idx ON $name (id, c1) WHERE (c2 != true);`, "$name", parentName1))

	nRows := 1000
	// needs more than the default 3 because of the constraints
	nRetries := 20
	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables: []*config.Table{{
			Name:       parentName1,
			MaxRetries: nRetries,
		}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testMixMultipleConstraints(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	exec(t, db, fmt.Sprintf(`
DROP TABLE IF EXISTS %s;
DROP TABLE IF EXISTS %s;
CREATE TABLE %s (
    id text PRIMARY KEY,
    c1 text,
	c2 text NOT NULL
);

CREATE TABLE %s (
    id text PRIMARY KEY,
    c1 text REFERENCES %s (id),
	c2 text NOT NULL
);

CREATE UNIQUE INDEX testMixMultipleConstraints_idx2 ON %s (id, c2);
`, parentName1, childName1, childName1, parentName1, childName1, childName1))

	nRows := 1000
	nRetries := 20
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables:     []*config.Table{{Name: parentName1}, {Name: childName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testCheckConstraintOnColumn(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer CHECK (id = 700686412)
);`, "$name", parentName1))

	nRows := 1000
	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables:  []*config.Table{{Name: parentName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testChainedCheckConstraints(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer,
    c1 integer CHECK (c1 = 0),
    c2 integer,
    c3 integer,
    CHECK (c2 = c1),
    CHECK (c3 = c2)
);`, "$name", parentName1))

	nRows := 1000
	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables:  []*config.Table{{Name: parentName1}},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testMultipleFKsToSameTable(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	q := `
DROP TABLE IF EXISTS $parent1;
DROP TABLE IF EXISTS $child1;
CREATE TABLE $child1 (
    id_child text PRIMARY KEY,
    c1_child text
);

CREATE TABLE $parent1 (
    id text REFERENCES $child1,
    c1 text REFERENCES $child1,
    c2 text NOT NULL
);
`
	q = strings.ReplaceAll(q, "$parent1", parentName1)
	q = strings.ReplaceAll(q, "$child1", childName1)
	exec(t, db, q)

	nRows := 1000
	nRetries := 20
	cfg := config.Seeder{
		MaxRows:    nRows,
		MaxRetries: nRetries,
		SeedAll:    new(false),
		Tables: []*config.Table{
			{
				Name: parentName1,
				SQLFilter: fmt.Sprintf(
					"SELECT * FROM %s JOIN %s ON %s.c2 = %s.c1_child",
					parentName1, childName1, parentName1, childName1,
				),
			},
			{
				Name:      childName1,
				SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE c1_child = 'abc'", childName1),
			},
		},
	}
	seedTableTest(t, db, cfg, parentName1, nRows)
}

func testFKThatIsNotPartOfValueConstraint(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")
	childName2 := genChildTableName(testName, "2")

	q := `
DROP TABLE IF EXISTS $parent1;
DROP TABLE IF EXISTS $child1;
DROP TABLE IF EXISTS $child2;
CREATE TABLE $child1 (
	i timestamptz,
    id_child text PRIMARY KEY,
    c1_child text
);

CREATE TABLE $child2 (
	i timestamptz,
    id_child2 text PRIMARY KEY,
    c1_child2 text
);

CREATE TABLE $parent1 (
    id text REFERENCES $child1,
    c1 text REFERENCES $child2,
    c2 text NOT NULL
);
`
	q = strings.ReplaceAll(q, "$parent1", parentName1)
	q = strings.ReplaceAll(q, "$child1", childName1)
	q = strings.ReplaceAll(q, "$child2", childName2)

	for range 100 {
		exec(t, db, q)

		nRows := 2
		cfg := config.Seeder{
			MaxRows: nRows,
			SeedAll: new(false),
			Tables: []*config.Table{
				{
					Name: parentName1,
					SQLFilter: fmt.Sprintf(
						"SELECT * FROM %s JOIN %s ON %s.c2 = %s.c1_child",
						parentName1, childName1, parentName1, childName1,
					),
				},
				{
					Name:      childName1,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE c1_child = 'ze'", childName1),
				},
				{
					Name:      childName2,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE c1_child2 = 'qwerty'", childName2),
				},
			},
		}
		seedTableTest(t, db, cfg, parentName1, nRows)
	}
}

func testSeedOfDependencyTree(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()
	/*
			+---+       +---> c2
			|    \      |
		p1 -+---> c1 ---+---> c22 ---> c3
			|
			+---> c11 ------> c222
	*/

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")
	childName11 := genChildTableName(testName, "11")
	childName2 := genChildTableName(testName, "2")
	childName22 := genChildTableName(testName, "22")
	childName222 := genChildTableName(testName, "222")
	childName3 := genChildTableName(testName, "3")

	q := `
DROP TABLE IF EXISTS $p1;
DROP TABLE IF EXISTS $c1;
DROP TABLE IF EXISTS $c11;
DROP TABLE IF EXISTS $c2;
DROP TABLE IF EXISTS $c22;
DROP TABLE IF EXISTS $c222;
DROP TABLE IF EXISTS $c3;
CREATE TABLE $c3 (
	id3 text PRIMARY KEY
);
CREATE TABLE $c2 (
	id2 text PRIMARY KEY,
	c1 text,
	c2 text
);
CREATE TABLE $c22 (
	id22 text PRIMARY KEY,
	ref_c3 text REFERENCES $c3
);
CREATE TABLE $c222 (
	id222 text PRIMARY KEY
);
CREATE TABLE $c1 (
	id1 text PRIMARY KEY,
	ref_c2 text REFERENCES $c2,
	ref_c22 text REFERENCES $c22,
	c1 text
);
CREATE TABLE $c11 (
    id11 text PRIMARY KEY,
	ref_c222 text REFERENCES $c222
);
CREATE TABLE $p1 (
	id text,
	ref_c1_1 text REFERENCES $c1,
	ref_c1_2 text REFERENCES $c1,
	ref_c11 text REFERENCES $c11,
	vessel_id text
);
`
	q = strings.ReplaceAll(q, "$p1", parentName1)
	q = strings.ReplaceAll(q, "$c1", childName1)
	q = strings.ReplaceAll(q, "$c11", childName11)
	q = strings.ReplaceAll(q, "$c2", childName2)
	q = strings.ReplaceAll(q, "$c22", childName22)
	q = strings.ReplaceAll(q, "$c222", childName222)
	q = strings.ReplaceAll(q, "$c3", childName3)

	for range 100 {
		exec(t, db, q)

		nRows := 10
		nRetries := 25
		cfg := config.Seeder{
			MaxRows:    nRows,
			MaxRetries: nRetries,
			SeedAll:    new(false),
			Tables: []*config.Table{
				{
					Name:      parentName1,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s, %s WHERE 1=1", parentName1, childName1),
				},
				{
					Name: childName1,
					SQLFilter: fmt.Sprintf(
						"SELECT * FROM %s WHERE %s.c1 = 'something'", childName1, childName1,
					),
				},
				{
					Name:      childName11,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE 1=1", childName11),
				},
				{
					Name:      childName2,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE c2 = 'a' OR c2 = 'b' OR c2 = 'c'", childName2),
				},
				{
					Name:      childName22,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE 1=1", childName22),
				},
				{
					Name:      childName222,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE 1=1", childName222),
				},
				{
					Name:      childName3,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE 1=1", childName3),
				},
			},
		}
		seedTableTest(t, db, cfg, parentName1, nRows)
	}
}

func testFKThatIsPartOfQueryConstraint(t *testing.T, testName string, db *sqlx.DB) {
	t.Helper()

	parentName1 := genParentTableName(testName, "1")
	childName1 := genChildTableName(testName, "1")

	q := `
DROP TABLE IF EXISTS $parent1;
DROP TABLE IF EXISTS $child1;
CREATE TABLE $child1 (
    id_child text PRIMARY KEY,
    c1_child text
);

CREATE TABLE $parent1 (
    id text REFERENCES $child1,
    c1 text REFERENCES $child1,
    c2 text NOT NULL
);
`
	q = strings.ReplaceAll(q, "$parent1", parentName1)
	q = strings.ReplaceAll(q, "$child1", childName1)

	for range 100 {
		exec(t, db, q)

		nRows := 10
		nRetries := 30
		cfg := config.Seeder{
			MaxRows:    nRows,
			MaxRetries: nRetries,
			SeedAll:    new(false),
			Tables: []*config.Table{
				{
					Name:      childName1,
					SQLFilter: fmt.Sprintf("SELECT * FROM %s WHERE 1=1", childName1),
				},
				{
					Name: parentName1,
					SQLFilter: fmt.Sprintf(
						"SELECT * FROM %s JOIN %s ON %s.id = %s.id_child WHERE %s.c2 = %s.c1_child AND %s.c1 = %s.c1_child",
						parentName1, childName1, parentName1, childName1, parentName1, childName1, parentName1, childName1,
					),
				},
			},
		}
		seedTableTest(t, db, cfg, parentName1, nRows)
	}
}

func seedTableTest(t *testing.T, db *sqlx.DB, cfg config.Seeder, tableName string, nRows int) {
	t.Helper()

	err := cfg.Validate()
	require.NoError(t, err)
	sd := seeder.New(cfg, seeder.NewPostgres(db.DB, cfg))
	err = sd.Seed(t.Context())
	require.NoError(t, err)
	rows := struct {
		Count int64 `db:"count"`
	}{}
	q := fmt.Sprintf(`SELECT COUNT(*) as count FROM %s`, tableName)
	err = db.Get(&rows, q)
	require.NoError(t, err)
	require.Equal(t, int64(nRows), rows.Count)
}

func exec(t *testing.T, db *sqlx.DB, q string) {
	t.Helper()
	_, err := db.Exec(q)
	require.NoError(t, err)
}
