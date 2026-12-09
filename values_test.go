package sdb

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type valuesTestModel struct{}

func (valuesTestModel) Table() string { return "test.values" }

type valuesTestStatus string

func TestValueToPostgresValue(t *testing.T) {
	str := "x'y"
	var nilStr *string
	tests := []struct {
		name string
		arg  any
		want string
	}{
		{"nil", nil, "null"},
		{"string", "it's", `'it''s'`},
		{"keyword strings are quoted", "null", "'null'"},
		{"default string is quoted", "default", "'default'"},
		{"raw", Raw("now()"), "now()"},
		{"default", Default, "DEFAULT"},
		{"int", 42, "42"},
		{"bool", true, "true"},
		{"named string is quoted", valuesTestStatus("a'); drop table x; --"), `'a''); drop table x; --'`},
		{"pointer", &str, `'x''y'`},
		{"nil pointer", nilStr, "null"},
		{"time", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "'2026-01-02T03:04:05Z'"},
		{"json.RawMessage", json.RawMessage(`{"a":"b'c"}`), `'{"a":"b''c"}'`},
		{"map", map[string]any{"a": "b'c"}, `'{"a":"b''c"}'`},
		{"empty slice", []string{}, "'{}'"},
		{"int slice", []int{1, 2}, "'{1,2}'"},
		{"string slice", []string{"a,b", `c"d`, `e\f`, "g'h"}, `'{"a,b","c\"d","e\\f","g''h"}'`},
		{"slice with nil", []any{"a", nil}, `'{"a",NULL}'`},
		{"slice with null string", []any{"null"}, `'{"null"}'`},
		{"slice of pointers", []*string{&str}, `'{"x''y"}'`},
		{"nested slice", [][]int{{1, 2}, {3, 4}}, "'{{1,2},{3,4}}'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValueToPostgresValue(tt.arg); got != tt.want {
				t.Fatalf("ValueToPostgresValue(%#v) = %s, want %s", tt.arg, got, tt.want)
			}
		})
	}
}

// Значение из массива не должно выходить за пределы строкового литерала
func TestArrayValueCannotBreakOutOfLiteral(t *testing.T) {
	where := NewWhere("id = any(?)", []string{"a'); drop table x; --"})
	if want := `id = any('{"a''); drop table x; --"}')`; where != want {
		t.Fatalf("NewWhere() = %s, want %s", where, want)
	}

	q := Create(Sdb{}, valuesTestModel{}).Values(Map{"tags": []any{"x'", `y"`}})
	sql, err := q.query.getQuery()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, `'{"x''","y\""}'`) {
		t.Fatalf("unexpected insert: %s", sql)
	}
}

func TestSelectOneHasLimit(t *testing.T) {
	sql, err := SelectOne(Sdb{}, valuesTestModel{}).Where("id = ?", 1).query.getQuery()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "LIMIT 1") {
		t.Fatalf("SelectOne must limit the query to one row: %s", sql)
	}
}

func TestGroupByFromJSON(t *testing.T) {
	var group any
	if err := json.Unmarshal([]byte(`["building_id", "room_id"]`), &group); err != nil {
		t.Fatal(err)
	}
	sql, err := SelectAllMap(Sdb{}, valuesTestModel{}).Fields("building_id, room_id, count(*) as total").GroupBy(group).query.getQuery()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, `GROUP BY "building_id", "room_id"`) {
		t.Fatalf("GroupBy from JSON array was ignored: %s", sql)
	}
}

func TestIgnoreNullValues(t *testing.T) {
	var nilStr *string
	sql, err := Update(Sdb{}, valuesTestModel{}).
		Values(Map{"a": nilStr, "b": 1}, IgnoreNullValues).
		Where("id = ?", 1).query.getQuery()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sql, `"a"`) || !strings.Contains(sql, `"b" = 1`) {
		t.Fatalf("unexpected update: %s", sql)
	}
}

func TestValuesOrderIsStable(t *testing.T) {
	values := Map{"c": 3, "a": 1, "b": 2, "d": nil}
	want := `INSERT INTO test.values ("a", "b", "c", "d") VALUES (1, 2, 3, null) `
	for i := 0; i < 20; i++ {
		sql, err := Create(Sdb{}, valuesTestModel{}).Values(values).query.getQuery()
		if err != nil {
			t.Fatal(err)
		}
		if sql != want {
			t.Fatalf("getQuery() = %q, want %q", sql, want)
		}
	}

	sql, err := Update(Sdb{}, valuesTestModel{}).Values(values).Where("id = ?", 1).query.getQuery()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, `SET "a" = 1, "b" = 2, "c" = 3, "d" = null`) {
		t.Fatalf("unexpected update: %s", sql)
	}
}

func TestQueryContext(t *testing.T) {
	ctx, cancel := Sdb{}.queryContext()
	defer cancel()
	if _, ok := ctx.Deadline(); ok {
		t.Fatal("no timeout configured, context must not have a deadline")
	}

	ctx, cancel = Sdb{}.WithTimeout(time.Second).queryContext()
	defer cancel()
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) > time.Second {
		t.Fatalf("timeout not applied: %v %v", deadline, ok)
	}

	parent, cancelParent := context.WithCancel(context.Background())
	ctx, cancel = Sdb{}.WithContext(parent).queryContext()
	defer cancel()
	cancelParent()
	select {
	case <-ctx.Done():
	default:
		t.Fatal("query context must be cancelled with the handle context")
	}
}
