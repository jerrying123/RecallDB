package table_test

import (
	"testing"
	"engine/table"
)

func TestNewTable (t *testing.T) {
	schema := table.Schema{
		Columns: []table.Column{
			{Name: "id", Type: table.TypeInt},
			{Name: "name", Type: table.TypeString},
		},
	}
	tbl := table.NewTable("test", schema)
	if len(tbl.Rows) != 0 {
		t.Fatalf(`Length of new table is not 0, it is %d`, len(tbl.Rows));
	}
	if len(tbl.Schema.Columns) != 2{
		t.Fatalf(`Number of new columns in table is not 2, it is %d`, len(tbl.Schema.Columns));
	}
}

func TestAddRows (t *testing.T) {
	schema := table.Schema{
		Columns: []table.Column{
			{Name: "id", Type: table.TypeInt},
			{Name: "name", Type: table.TypeString},
		},
	}
	tbl := table.NewTable("test", schema)
	if len(tbl.Rows) != 0 {
		t.Fatalf(`Length of new table is not 0, it is %d`, len(tbl.Rows))
	}
	newRow := table.Row{
		Values: []any{1, "hello"},
	}
	tbl.AddRows([]table.Row{newRow})
	if len(tbl.Rows) != 1{
		t.Fatalf(`Length of new table is not 1, it is %d`, len(tbl.Rows))
	}
	newRows := []table.Row{
		{Values: []any{2, "bye"}},
		{Values: []any{3, "hi"}},
	}
	tbl.AddRows(newRows)
	if len(tbl.Rows) != 3{
		t.Fatalf(`Length of new table is not 3, it is %d`, len(tbl.Rows))
	}
	errRow := table.Row{
		Values: []any{1,2,3},
	}
	msg := tbl.AddRows([]table.Row{errRow})
	if len(tbl.Rows) != 3 {
		t.Fatalf(`Length of new table is not 3, it is %d`, len(tbl.Rows))
	}
	if msg == nil {
		t.Fatalf(`Error in adding rows, but error was not found.`)
	}

	errTypeRows := []table.Row{
		{Values: []any{1,2}},
		{Values: []any{"1","2"}},
	}
	msg = tbl.AddRows(errTypeRows)
	if len(tbl.Rows) != 3 {
		t.Fatalf(`Length of new table is not 3, it is %d`, len(tbl.Rows))
	}
	if msg == nil {
		t.Fatalf(`Error in adding rows, but error was not found.`)
	}

	errAtomicityRows := []table.Row{
		{Values: []any {3, "hello"}},
		{Values: []any {"wrong", "string"}},
	}
	msg = tbl.AddRows(errAtomicityRows)
	if len(tbl.Rows) != 3 {
		t.Fatalf(`Length of new table is not 3, it is %d`, len(tbl.Rows))
	}
	if msg == nil {
		t.Fatalf(`Error in adding rows, but error was not found.`)
	}
}