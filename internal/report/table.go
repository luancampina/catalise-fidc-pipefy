package report

import (
	"fmt"
	"strings"
)

// Table representa uma tabela formatada para o terminal.
type Table struct {
	Headers []string
	Rows    [][]string
	Widths  []int
}

// NewTable cria uma nova tabela com os cabeçalhos especificados.
func NewTable(headers ...string) *Table {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	return &Table{
		Headers: headers,
		Widths:  widths,
	}
}

// AddRow adiciona uma linha à tabela.
func (t *Table) AddRow(values ...string) {
	row := make([]string, len(t.Headers))
	for i := 0; i < len(t.Headers) && i < len(values); i++ {
		row[i] = values[i]
		if len(values[i]) > t.Widths[i] {
			t.Widths[i] = len(values[i])
		}
	}
	t.Rows = append(t.Rows, row)
}

// Print imprime a tabela formatada no terminal.
func (t *Table) Print() {
	// Top border
	t.printBorder("┌", "┬", "┐")

	// Headers
	t.printRow(t.Headers, BoldCyan)

	// Header separator
	t.printBorder("├", "┼", "┤")

	// Data rows
	for _, row := range t.Rows {
		t.printRow(row, "")
	}

	// Bottom border
	t.printBorder("└", "┴", "┘")
}

// printBorder imprime uma borda horizontal.
func (t *Table) printBorder(left, mid, right string) {
	parts := make([]string, len(t.Widths))
	for i, w := range t.Widths {
		parts[i] = strings.Repeat("─", w+2)
	}
	fmt.Println(left + strings.Join(parts, mid) + right)
}

// printRow imprime uma linha da tabela.
func (t *Table) printRow(values []string, color string) {
	parts := make([]string, len(values))
	for i, v := range values {
		padded := fmt.Sprintf(" %-*s ", t.Widths[i], v)
		if color != "" && UseColors {
			padded = color + padded + Reset
		}
		parts[i] = padded
	}
	fmt.Println("│" + strings.Join(parts, "│") + "│")
}
