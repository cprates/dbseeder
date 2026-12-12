package postgres

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTableNameQuotedFQ(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		schema string
		table  string
		want   string
	}{
		{
			name:   "lowercase",
			schema: "public",
			table:  "users",
			want:   `"public"."users"`,
		},
		{
			name:   "quoted mixed case",
			schema: "public",
			table:  "TABLE_IN_UPPER_CASE",
			want:   `"public"."TABLE_IN_UPPER_CASE"`,
		},
		{
			name:   "embedded quote",
			schema: "public",
			table:  `weird"name`,
			want:   `"public"."weird""name"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TableName{schema: tt.schema, name: tt.table}.QuotedFQ()
			require.Equal(t, got, tt.want)
		})
	}
}
