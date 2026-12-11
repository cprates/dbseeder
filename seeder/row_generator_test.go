package seeder

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cprates/dbseeder/internal/ir"
	"github.com/cprates/dbseeder/internal/logger"
)

type stringVal struct{ v any }

func (s stringVal) Val() any { return s.v }

func (s stringVal) Cmp(l, r any) int {
	if l == nil || r == nil {
		if l == nil && r == nil {
			return 0
		}
		if l == nil {
			return -1
		}
		return 1
	}
	return cmp.Compare(fmt.Sprint(l), fmt.Sprint(r))
}

func textColumn(name string) Column {
	return Column{
		name: name,
		generateVal: func() ColumnVal {
			return stringVal{"generated"}
		},
		wrapValue: func(val any) ColumnVal {
			return stringVal{val}
		},
	}
}

func textColumns(_, _ string) []Column {
	return []Column{textColumn("c1"), textColumn("c2")}
}

func col(table, name string) ir.OperandColumn {
	return ir.NewOperandColumn("public", table, name)
}

func eqConst(table, name, val string) ir.OpEqual {
	return ir.Equal(col(table, name), ir.NewOperandConstant(val))
}

func neqConst(table, name, val string) ir.OpNotEqual {
	return ir.NotEqual(col(table, name), ir.NewOperandConstant(val))
}

func genValue(expr ir.Expression) any {
	rows := NewRowGenerator(logger.NewNullLogger(), expr, textColumns).Gen()
	row := rows.GetForTable("public.t")
	if row["c1"] == nil {
		return nil
	}
	return row["c1"].Val()
}

func TestOpposingOpsOnSameColumn(t *testing.T) {
	t.Skip()
	t.Parallel()

	// (c1 = 'a' OR c1 = 'b') AND c1 <> 'b'  — only 'a' satisfies both
	expr := ir.And(
		ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
		neqConst("t", "c1", "b"),
	)
	for range 50 {
		require.Equal(t, "a", genValue(expr))
	}

	// exclusion written before the alternatives has to be visible when the value is chosen
	expr = ir.And(
		neqConst("t", "c1", "b"),
		ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
	)
	for range 50 {
		require.Equal(t, "a", genValue(expr))
	}

	// c1 = 'a' AND c1 <> 'b' keeps the equality instead of replacing it with a random value
	expr = ir.And(eqConst("t", "c1", "a"), neqConst("t", "c1", "b"))
	for range 20 {
		require.Equal(t, "a", genValue(expr))
	}

	// IN ('a','b','c','d') AND NOT IN ('a','b') AND c1 <> 'c' -> 'd'
	expr = ir.And(
		ir.Or(
			ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
			ir.Or(eqConst("t", "c1", "c"), eqConst("t", "c1", "d")),
		),
		ir.And(
			ir.Not(ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b"))),
			neqConst("t", "c1", "c"),
		),
	)
	for range 30 {
		require.Equal(t, "d", genValue(expr))
	}

	// IN ('a','b','c','d') AND c1 <> 'c' -> a, b or d, never c, and not an unconstrained string
	expr = ir.And(
		ir.Or(
			ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
			ir.Or(eqConst("t", "c1", "c"), eqConst("t", "c1", "d")),
		),
		neqConst("t", "c1", "c"),
	)
	seen := map[any]int{}
	for range 60 {
		val := genValue(expr)
		require.Contains(t, []any{"a", "b", "d"}, val)
		seen[val]++
	}
	require.Contains(t, seen, "a")
	require.Contains(t, seen, "b")
	require.Contains(t, seen, "d")

	// two inclusion lists on the same column intersect
	expr = ir.And(
		ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
		ir.Or(eqConst("t", "c1", "b"), eqConst("t", "c1", "c")),
	)
	for range 20 {
		require.Equal(t, "b", genValue(expr))
	}

	// a plain OR still uses every alternative
	expr = ir.Or(
		ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
		eqConst("t", "c1", "c"),
	)
	seen = map[any]int{}
	for range 60 {
		val := genValue(expr)
		require.Contains(t, []any{"a", "b", "c"}, val)
		seen[val]++
	}
	require.Contains(t, seen, "a")
	require.Contains(t, seen, "b")
	require.Contains(t, seen, "c")

	// NOT IN stays an exclusion: the generated value is not one of the listed constants
	expr = ir.Not(ir.Or(
		ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
		eqConst("t", "c1", "c"),
	))
	for range 10 {
		require.Equal(t, "generated", genValue(expr))
	}
}

func TestOpposingOpsKeepColumnCopy(t *testing.T) {
	t.Skip()
	t.Parallel()

	// c2 = c1 must observe the value chosen for c1, not a value discarded by c1 <> 'b'
	expr := ir.And(
		ir.And(
			ir.Or(eqConst("t", "c1", "a"), eqConst("t", "c1", "b")),
			neqConst("t", "c1", "b"),
		),
		ir.Equal(col("t", "c2"), col("t", "c1")),
	)
	for range 20 {
		rows := NewRowGenerator(logger.NewNullLogger(), expr, textColumns).Gen()
		row := rows.GetForTable("public.t")
		require.Equal(t, "a", row["c1"].Val())
		require.Equal(t, "a", row["c2"].Val())
	}
}

type domainRecorder struct {
	excluded []string
	above    []string
}

func (d *domainRecorder) Above(constant string, _ bool) { d.above = append(d.above, constant) }
func (d *domainRecorder) Below(string, bool)            {}
func (d *domainRecorder) Exclude(constant string)       { d.excluded = append(d.excluded, constant) }
func (d *domainRecorder) Gen() any                      { return "from-domain" }

func TestChoiceFilteredBeforeDomain(t *testing.T) {
	t.Skip()
	t.Parallel()

	domain := &domainRecorder{}
	columns := func(_, _ string) []Column {
		return []Column{{
			name:        "c1",
			generateVal: func() ColumnVal { return stringVal{"generated"} },
			wrapValue:   func(val any) ColumnVal { return stringVal{val} },
			newDomain:   func() ValueDomain { return domain },
		}}
	}

	// c1 IN ('1','2','3') AND c1 <> '2'. The domain records the exclusion, but the value comes from
	// the alternatives that remain
	expr := ir.And(
		ir.Or(
			ir.Or(eqConst("t", "c1", "1"), eqConst("t", "c1", "2")),
			eqConst("t", "c1", "3"),
		),
		neqConst("t", "c1", "2"),
	)
	seen := map[any]struct{}{}
	for range 30 {
		rows := NewRowGenerator(logger.NewNullLogger(), expr, columns).Gen()
		val := rows.GetForTable("public.t")["c1"].Val()
		require.Contains(t, []any{"1", "3"}, val)
		seen[val] = struct{}{}
	}
	require.Contains(t, seen, "1")
	require.Contains(t, seen, "3")

	// a bare exclusion still narrows the domain and the domain generates the value
	domain2 := &domainRecorder{}
	columns2 := func(_, _ string) []Column {
		return []Column{{
			name:        "c1",
			generateVal: func() ColumnVal { return stringVal{"generated"} },
			wrapValue:   func(val any) ColumnVal { return stringVal{val} },
			newDomain:   func() ValueDomain { return domain2 },
		}}
	}
	expr = ir.And(
		ir.GT(col("t", "c1"), ir.NewOperandConstant("0")),
		neqConst("t", "c1", "2"),
	)
	rows := NewRowGenerator(logger.NewNullLogger(), expr, columns2).Gen()
	require.Equal(t, "from-domain", rows.GetForTable("public.t")["c1"].Val())
	require.Equal(t, []string{"2"}, domain2.excluded)
	require.Equal(t, []string{"0"}, domain2.above)
}
