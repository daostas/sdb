package sdb

import (
	"encoding/json"
	"strings"
	"testing"
)

func parseHavingJSON(t *testing.T, raw string) (string, error) {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(err)
	}
	return ParseHaving(v)
}

func TestParseHaving(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{`{"count(*)[>]": 1}`, `COUNT(*) > 1`},
		{`{"sum(total)[<-]": 100}`, `SUM("total") <= 100`},
		{`{"MAX(start_time)[>]": "2026-01-01"}`, `MAX("start_time") > '2026-01-01'`},
		{`{"count(id)": 2}`, `COUNT("id")::text = '2'`},
		{`{"avg(temperature)[>]": 1.5}`, `AVG("temperature") > '1.5'`},
		{`{"building_id[!]": null}`, `"building_id"::text is not null`},
		{`{"min(title)[%]": "a'b"}`, `MIN("title")::text like '%a''b%'`},
		{`{"count(*)[:]": "[1{;}5]"}`, `COUNT(*) between 1 and 5`},
		{`{"sum(total)[>]": 1, "count(*)[>]": 2}`, `COUNT(*) > 2 and SUM("total") > 1`},
	}
	for _, tt := range tests {
		got, err := parseHavingJSON(t, tt.raw)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tt.raw, err)
		}
		if got != tt.want {
			t.Fatalf("%s: got %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestParseHavingRejectsInjection(t *testing.T) {
	for _, raw := range []string{
		`"(select count(*) from settings.\"user\") > 0"`,
		`{"(select 1)[>]": 0}`,
		`{"count(*) > 0 or 1=1 --": 1}`,
		`{"sum(a,b)[>]": 1}`,
		`{"sum(*)[>]": 1}`,
		`{"count(*)[;drop]": 1}`,
		`{"count(*)[>]": ""}`,
		`{"count(*)[>]": "1||id=2"}`,
		`{"count(*)[>]": {"a": 1}}`,
		`{"lower(title)": "a"}`,
	} {
		if got, err := parseHavingJSON(t, raw); err == nil {
			t.Fatalf("%s: expected error, got %q", raw, got)
		}
	}

	// Значение всегда экранируется — выйти из строкового литерала нельзя
	got, err := parseHavingJSON(t, `{"max(title)[>]": "a' or 1=1 --"}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `MAX("title") > 'a'' or 1=1 --'`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHavingInQuery(t *testing.T) {
	var having any
	if err := json.Unmarshal([]byte(`{"count(*)[>]": 1}`), &having); err != nil {
		t.Fatal(err)
	}
	sql, err := SelectAllMap(Sdb{}, valuesTestModel{}).Fields("building_id, count(*) as total").
		GroupBy("building_id").Having(having).query.getQuery()
	if err != nil {
		t.Fatal(err)
	}
	if want := `GROUP BY "building_id" HAVING COUNT(*) > 1 `; !strings.Contains(sql, want) {
		t.Fatalf("unexpected query: %s", sql)
	}

	// Ошибка в условии от клиента не превращается в SQL
	if _, err = SelectAllMap(Sdb{}, valuesTestModel{}).GroupBy("id").
		Having(Map{"(select 1)[>]": 0}).query.getQuery(); err == nil {
		t.Fatal("expected error for invalid having")
	}
}
