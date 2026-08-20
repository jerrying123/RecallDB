package table

import (
	"fmt"
)
type Table struct {
	Name string
	Rows []Row
	Schema Schema 
}

type Row struct { 
	Values []any
}
type Column struct {
	Name string
	Type DataType
}

type Schema struct {
	Columns []Column
}

type DataType int
const (
	TypeInt DataType = iota
	TypeString
	TypeFloat
)

func NewTable(name string, schema Schema) *Table {
	return &Table{Name: name, Schema: schema}
}

func (t *Table) AddRows(rows []Row) error{
	for i, row := range rows{
		if len(row.Values) == len(t.Schema.Columns){
			for j, val := range row.Values{
				switch t.Schema.Columns[j].Type {
				case TypeInt:
					if _, ok := val.(int); !ok{
						return fmt.Errorf("Type is incorrect on row %d and value %d, got int", i, j)
					}
				case TypeString:
					if _, ok := val.(string); !ok{
						return fmt.Errorf("Type is incorrect on row %d and value %d, got string", i, j)
					}
				case TypeFloat:
					if _, ok := val.(float64); !ok{
						return fmt.Errorf("Type is incorrect on row %d and value %d, got float", i, j)
					}
				default:
					return fmt.Errorf("Type is incorrect on row %d and value %d, got %T", i, j, val)
				}
			}
		} else {
			return fmt.Errorf("row has %d values, want %d", len(row.Values), len(t.Schema.Columns))
		}
	}
	for _, row := range rows{
		t.Rows = append(t.Rows, row)
	}
	return nil
}