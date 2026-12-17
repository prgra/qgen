package csv

import (
	"database/sql"
	"testing"
	"time"
)

func TestCSV(t *testing.T) {
	type C struct {
		ID    int `csv:"-"`
		Name  string
		Age   int       `csv:"возраст"`
		Birth time.Time `csv:"birth" time:"2006-01-02"`
	}
	rows := []C{
		{ID: 1, Name: "John", Age: 30, Birth: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: 2, Name: `Mary "M"`, Age: 25},
	}
	got := MarshalCSV(rows, ";", `"`)
	want := []string{
		`"Name";"возраст";"birth"`,
		`"John";30;"1980-01-01"`,
		`"Mary ""M""";25;`,
	}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestNoHeaderAndEscaping(t *testing.T) {
	type C struct {
		ID   string         `csv:"id"`
		Note sql.NullString `csv:"note"`
		Age  sql.NullInt64  `csv:"age"`
		Amt  float64        `csv:"amt"`
		Flag bool           `csv:"flag"`
	}
	rows := []C{
		{ID: "a;b", Note: sql.NullString{String: "ООО \"Ромашка\"", Valid: true}, Age: sql.NullInt64{Int64: 5, Valid: true}, Amt: 12.5, Flag: true},
		{ID: "c\nd", Note: sql.NullString{String: "x", Valid: true}, Amt: 1},
	}
	got := MarshalCSVNoHeader(rows, ";", `"`)
	want := []string{
		`"a b";"ООО ""Ромашка""";"5";"12,50";"да"`,
		`"c d";"x";"";"1,00";"нет"`,
	}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

// TestLegacyNoQuotes проверяет, что старые выгрузки (sdelim="") не изменились.
func TestLegacyNoQuotes(t *testing.T) {
	type C struct {
		Name string `csv:"name"`
		Age  int    `csv:"age"`
	}
	got := MarshalCSV([]C{{Name: `ООО "Ромашка"`, Age: 3}}, ";", "")
	want := []string{
		`name;age`,
		`ООО 'Ромашка';3`,
	}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %q, want %q", i, got[i], want[i])
		}
	}
}
