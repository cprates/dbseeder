//go:build integration_tests

package seeder_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"

	"github.com/cprates/dbseeder/config"
	"github.com/cprates/dbseeder/internal/postgres"
)

var psqlTestsSet = map[string]Test{
	"testINOperand":                           testINOperand,
	"testSingleColPK":                         testSingleColPK,
	"testMultipleColPK":                       testMultipleColPK,
	"testSingleColFK":                         testSingleColFK,
	"testMultiColFK":                          testMultiColFK,
	"testImplicitMultiColFK":                  testImplicitMultiColFK,
	"testMultiColFKNotOrdered":                testMultiColFKNotOrdered,
	"testRowsAreLimitedByFKs":                 testRowsAreLimitedByFKs,
	"testMultiColAndMultipleFKsSharingColumn": testMultiColAndMultipleFKsSharingColumn,
	"testComposedPKIsAlsoFKs":                 testComposedPKIsAlsoFKs,
	"testSelfRefTable":                        testSelfRefTable,
	"testUniqueIndex":                         testUniqueIndex,
	"testPartialUniqueIndex":                  testPartialUniqueIndex,
	"testMixMultipleConstraints":              testMixMultipleConstraints,
	"testCheckConstraintOnColumn":             testCheckConstraintOnColumn,
	"testChainedCheckConstraints":             testChainedCheckConstraints,
	"testMultipleFKsToSameTable":              testMultipleFKsToSameTable,
	"testFKThatIsNotPartOfValueConstraint":    testFKThatIsNotPartOfValueConstraint,
	"testSeedOfDependencyTree":                testSeedOfDependencyTree,
	"testFKThatIsPartOfQueryConstraint":       testFKThatIsPartOfQueryConstraint,
	"testUniqueIndexOnDateType":               testUniqueIndexOnDateType,
}

func genParentTableName(testName, id string) string {
	suffix := "_parent" + id
	return testName + suffix
}

func genChildTableName(testName, id string) string {
	suffix := "_child" + id
	return testName + suffix
}

func TestPsql(t *testing.T) {
	for name, test := range psqlTestsSet {
		t.Run(name, func(t *testing.T) {
			db := getPsqlDB(t)

			test(t, strings.ToLower(name), db)
		})
	}
}

func TestPsqlSupportedTypes(t *testing.T) {
	tableName := strings.ToLower(t.Name())
	fqName := TestsSchema + "." + tableName
	db := getPsqlDB(t)

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
DROP TYPE IF EXISTS myenumtype;
CREATE TYPE myenumtype AS ENUM ('A', 'B', 'C');
CREATE TABLE $name (
	c_bool boolean NOT NULL,
    c_text text NOT NULL,
	c_varchar varchar(15) NOT NULL,
	c_varchar_array varchar(15)[] NOT NULL,
	c_bpchar bpchar(15) NOT NULL,
	c_bpchar_array bpchar(15)[] NOT NULL,
	c_date date NOT NULL,
	c_uuid uuid NOT NULL,
	c_uuid_array uuid[] NOT NULL,
	c_timestamp timestamp NOT NULL,
	c_timestamptz timestamptz NOT NULL,
	c_int2 int2 NOT NULL,
	c_int4 int4 NOT NULL,
	c_int8 int8 NOT NULL,
    c_integer integer NOT NULL,
	c_numeric_def numeric NOT NULL,
	c_numeric_specific numeric(10, 5) NOT NULL,
	c_float4 float4 NOT NULL,
	c_float8 float8 NOT NULL,
	c_json json NOT NULL,
	c_jsonb jsonb NOT NULL,
	c_enum myenumtype NOT NULL,
	c_oid oid NOT NULL,
	c_bytea bytea NOT NULL
);`, "$name", fqName))

	nRows := 1000
	cfg := config.Seeder{
		MaxRows: nRows,
		SeedAll: new(false),
		Tables:  []*config.Table{{Name: tableName}},
	}

	seedTableTest(t, db, cfg, fqName, nRows)
}

func TestPsqlUniqueConstraints(t *testing.T) {
	testName := strings.ToLower(t.Name())
	parentName1 := genParentTableName(testName, "1")
	db := getPsqlDB(t)

	exec(t, db, strings.ReplaceAll(`
DROP TABLE IF EXISTS $name;
CREATE TABLE $name (
    id integer UNIQUE,
    c1 text,
    c2 text,
    c3 integer CONSTRAINT must_be_different UNIQUE,
    c4 text UNIQUE NULLS NOT DISTINCT,
    c5 text,
    c6 text,
    UNIQUE (c1, c2),
    UNIQUE NULLS NOT DISTINCT (c5)
);`, "$name", parentName1))

	nRows := 10000
	// needs more than the default 3 because of all the constraints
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

func getPsqlDB(t *testing.T) *sqlx.DB {
	t.Helper()

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=disable",
		os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD"), os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_DB"),
	)
	db, err := sqlx.Connect(postgres.DriverName, dsn)
	require.NoError(t, err)

	return db
}
