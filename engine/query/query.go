package query

import (
	"engine/table"
)

type Query struct { 
	Table *table.Table
	Columns []string
	GroupBy []string
	Filter []Filter
	Aggregates []Aggregate
}

type Filter struct {
	Column string
	Op Operation
	Value any
}

type Operation int
const (
	OpEq Operation = iota
)

type Aggregate struct {
	Func AggFunc
	Column string
}
type AggFunc int
const (
	SUM AggFunc = iota
)
func NewQuery(table *table.Table) *Query {
	return &Query{Table: table}
}

func (q *Query) Execute() {

}