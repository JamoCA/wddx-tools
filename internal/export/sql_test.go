package export

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"wddx-tools/internal/wddx"
)

func sqlRS() *wddx.Recordset {
	return &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "ID"}, {Name: "NAME"}, {Name: "OK"}, {Name: "DT"}},
		RowCount: 2,
		Columns: [][]wddx.Value{
			{wddx.Number(1), wddx.Number(2)},
			{wddx.String("O'Brien"), wddx.Null{}},
			{wddx.Bool(true), wddx.Bool(false)},
			{wddx.DateTime{Time: time.Date(2007, 1, 3, 9, 5, 0, 0, time.UTC)}, wddx.Null{}},
		},
	}
}

func TestSQLMSSQL(t *testing.T) {
	var b bytes.Buffer
	if err := SQL(sqlRS(), &b, SQLOptions{Dialect: DialectMSSQL, Table: "shops"}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	want1 := "INSERT INTO [shops] ([ID], [NAME], [OK], [DT]) VALUES (1, N'O''Brien', 1, '2007-01-03 09:05:00');"
	want2 := "INSERT INTO [shops] ([ID], [NAME], [OK], [DT]) VALUES (2, NULL, 0, NULL);"
	if !strings.Contains(out, want1) || !strings.Contains(out, want2) {
		t.Fatalf("got:\n%s", out)
	}
}

func TestSQLMySQL(t *testing.T) {
	var b bytes.Buffer
	if err := SQL(sqlRS(), &b, SQLOptions{Dialect: DialectMySQL, Table: "shops"}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "INSERT INTO `shops` (`ID`, `NAME`, `OK`, `DT`) VALUES (1, 'O''Brien', 1, '2007-01-03 09:05:00');") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestSQLANSI(t *testing.T) {
	var b bytes.Buffer
	if err := SQL(sqlRS(), &b, SQLOptions{Dialect: DialectANSI, Table: "shops"}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, `INSERT INTO "shops" ("ID", "NAME", "OK", "DT") VALUES (1, 'O''Brien', TRUE, TIMESTAMP '2007-01-03 09:05:00');`) {
		t.Fatalf("got:\n%s", out)
	}
}

func TestSQLMySQLBackslash(t *testing.T) {
	rs := &wddx.Recordset{
		Fields:   []wddx.Field{{Name: "V"}},
		RowCount: 1,
		Columns:  [][]wddx.Value{{wddx.String(`a\b`)}},
	}
	var b bytes.Buffer
	if err := SQL(rs, &b, SQLOptions{Dialect: DialectMySQL, Table: "t"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `'a\\b'`) {
		t.Fatalf("got %s", b.String())
	}
}
