package koreograf

import (
	"fmt"
	"slices"
)

// Matrix is a fixed-size grid of cells, each found by its row and column.
type Matrix[T any] struct {
	cells   *Array[T] // row by row
	columns int
}

// NewMatrix declares a matrix holding a copy of rows, which must all have the
// same length.
func NewMatrix[T any](r *Recorder, name string, rows [][]T) *Matrix[T] {
	if len(rows) == 0 {
		panic("koreograf: a matrix needs at least one row and one column")
	}
	for i, row := range rows {
		if len(row) != len(rows[0]) {
			panic(fmt.Sprintf("koreograf: row %d of %s has %d cells, not %d", i, name, len(row), len(rows[0])))
		}
	}
	values := slices.Concat(rows...)
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = fmt.Sprint(v)
	}
	return newMatrix(r, name, len(rows[0]), values, text)
}

// NewBlankMatrix declares a matrix whose cells show nothing until they are
// written. Until then, they read as T's zero value.
func NewBlankMatrix[T any](r *Recorder, name string, rows, columns int) *Matrix[T] {
	n := max(rows, 0) * max(columns, 0)
	return newMatrix(r, name, columns, make([]T, n), make([]string, n))
}

func newMatrix[T any](r *Recorder, name string, columns int, values []T, text []string) *Matrix[T] {
	if len(values) == 0 {
		panic("koreograf: a matrix needs at least one row and one column")
	}
	name = r.declare(name, "matrix")
	return &Matrix[T]{&Array[T]{r, r.scene.addMatrix(name, columns, text), values}, columns}
}

// index panics if the cell does not exist, as slice indexing does.
func (m *Matrix[T]) index(row, column int) int {
	if row < 0 || row >= m.Rows() || column < 0 || column >= m.columns {
		panic(fmt.Sprintf("koreograf: cell [%d][%d] is outside a %d by %d matrix", row, column, m.Rows(), m.columns))
	}
	return row*m.columns + column
}

func (m *Matrix[T]) Rows() int    { return m.cells.Len() / m.columns }
func (m *Matrix[T]) Columns() int { return m.columns }

// At reads a value. Reads are not recorded.
func (m *Matrix[T]) At(row, column int) T { return m.cells.At(m.index(row, column)) }

// Set writes a new value into a cell, which changes in place.
func (m *Matrix[T]) Set(row, column int, v T) { m.cells.Set(m.index(row, column), v) }

// Copy is Set(row, column, from.At(fromRow, fromColumn)), except that the value
// is shown sliding over from its source.
func (m *Matrix[T]) Copy(row, column int, from *Matrix[T], fromRow, fromColumn int) {
	m.cells.Copy(m.index(row, column), from.cells, from.index(fromRow, fromColumn))
}

// CopyFrom is Set(row, column, from.At(i)), shown sliding over from an array.
func (m *Matrix[T]) CopyFrom(row, column int, from *Array[T], i int) {
	m.cells.Copy(m.index(row, column), from, i)
}

// Swap exchanges two cells.
func (m *Matrix[T]) Swap(row1, column1, row2, column2 int) {
	m.cells.Swap(m.index(row1, column1), m.index(row2, column2))
}

// Highlight marks the element now in a cell for the current step.
func (m *Matrix[T]) Highlight(row, column int) { m.cells.Highlight(m.index(row, column)) }

// Mark marks the element now in a cell until it is unmarked. Marks follow their
// elements through swaps.
func (m *Matrix[T]) Mark(row, column int) { m.cells.Mark(m.index(row, column)) }

// MarkAs is Mark in another color. Marking again changes the color.
func (m *Matrix[T]) MarkAs(color Color, row, column int) { m.cells.MarkAs(color, m.index(row, column)) }

// Unmark removes the mark from the element now in a cell.
func (m *Matrix[T]) Unmark(row, column int) { m.cells.Unmark(m.index(row, column)) }

// HighlightRange highlights a block of cells between two corners, including both.
func (m *Matrix[T]) HighlightRange(row1, column1, row2, column2 int) {
	m.cells.Highlight(m.block(row1, column1, row2, column2)...)
}

// MarkRange marks a block of cells between two corners, including both.
func (m *Matrix[T]) MarkRange(row1, column1, row2, column2 int) {
	m.cells.Mark(m.block(row1, column1, row2, column2)...)
}

// MarkRangeAs is MarkRange in another color.
func (m *Matrix[T]) MarkRangeAs(color Color, row1, column1, row2, column2 int) {
	m.cells.MarkAs(color, m.block(row1, column1, row2, column2)...)
}

// UnmarkRange removes marks from a block of cells between two corners, including both.
func (m *Matrix[T]) UnmarkRange(row1, column1, row2, column2 int) {
	m.cells.Unmark(m.block(row1, column1, row2, column2)...)
}

func (m *Matrix[T]) block(row1, column1, row2, column2 int) (indexes []int) {
	for _, row := range span(row1, row2) {
		for _, column := range span(column1, column2) {
			indexes = append(indexes, m.index(row, column))
		}
	}
	return indexes
}

// Pointer declares a named pointer to a cell. It cannot leave the matrix.
func (m *Matrix[T]) Pointer(name string, row, column int) *MatrixPointer {
	i := m.index(row, column)
	return &MatrixPointer{m.cells.Pointer(name, i), m.index, m.columns}
}

// MatrixPointer is a labelled arrow to a cell of a matrix.
type MatrixPointer struct {
	pointer *Pointer
	index   func(row, column int) int
	columns int
}

// PointAt points p at another cell.
func (p *MatrixPointer) PointAt(row, column int) { p.pointer.PointAt(p.index(row, column)) }

func (p *MatrixPointer) Row() int    { return p.pointer.Index() / p.columns }
func (p *MatrixPointer) Column() int { return p.pointer.Index() % p.columns }
