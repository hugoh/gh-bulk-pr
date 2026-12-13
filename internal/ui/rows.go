package ui

import (
	"strings"

	"charm.land/bubbles/v2/table"
	"github.com/charmbracelet/x/ansi"
)

// When grouped, the table has a heading row above each repo's PRs, so table
// rows and m.prs indexes differ. The functions here translate between them.

func (m Model) startsGroup(idx int) bool {
	return idx == 0 || m.prs[idx].Repo != m.prs[idx-1].Repo
}

// rowOf is the table row showing m.prs[idx].
func (m Model) rowOf(idx int) int {
	if !m.grouped {
		return idx
	}

	row := idx

	for i := 0; i <= idx && i < len(m.prs); i++ {
		if m.startsGroup(i) {
			row++
		}
	}

	return row
}

// cursorPR is the index in m.prs of the PR under the cursor, or of the one
// below it when the cursor is on a heading.
func (m Model) cursorPR() int {
	row := m.table.Cursor()
	if !m.grouped || row < 0 {
		return row
	}

	headings := 0

	for idx := range m.prs {
		if m.startsGroup(idx) {
			headings++
		}

		if idx+headings >= row {
			return idx
		}
	}

	return len(m.prs)
}

func (m Model) setCursorPR(idx int) Model {
	m.table.SetCursor(m.rowOf(max(idx, 0)))

	return m
}

// skipHeading moves a cursor that has landed on a heading to the next PR in
// the direction it was going, from the row it came from.
func (m Model) skipHeading(from int) Model {
	row := m.table.Cursor()
	if !m.grouped || len(m.prs) == 0 || row == m.rowOf(m.cursorPR()) {
		return m
	}

	if row < from && row > 0 {
		m.table.MoveUp(1)
	} else {
		m.table.MoveDown(1)
	}

	return m
}

// withHeadings inserts a heading row, the repo name in the Title column, above
// each repo's rows.
func (m Model) withHeadings(rows []table.Row) []table.Row {
	if !m.grouped {
		return rows
	}

	out := make([]table.Row, 0, len(rows))

	for idx, row := range rows {
		if m.startsGroup(idx) {
			heading := make(table.Row, len(row))
			heading[titleColumn] = m.prs[idx].Repo
			out = append(out, heading)
		}

		out = append(out, row)
	}

	return out
}

// columns is the table's columns: grouped, the headings name the repo, so the
// Repo column is hidden and Title takes its room.
func (m Model) columns() []table.Column {
	cols := columnsForWidth(m.width)
	if m.grouped {
		cols[titleColumn].Width += cols[repoColumn].Width + cellPadding
		cols[repoColumn].Width = 0
	}

	return cols
}

// columnStart is the visible offset of the text of the column titled title,
// and its width.
func columnStart(cols []table.Column, title string) (int, int, bool) {
	start := 1 // the cell's left padding

	for _, col := range cols {
		if col.Title == title {
			return start, col.Width, true
		}

		if col.Width > 0 {
			start += col.Width + cellPadding
		}
	}

	return 0, 0, false
}

// colorHeadings redraws each heading row of the rendered table, the only rows
// without a PR number, as the repo name at the left edge.
func colorHeadings(rendered string, cols []table.Column) string {
	numStart, numWidth, _ := columnStart(cols, "#")
	titleStart, titleWidth, _ := columnStart(cols, "Title")
	lines := strings.Split(rendered, "\n")

	for idx := 1; idx < len(lines); idx++ {
		cell := func(start, width int) string {
			return strings.TrimSpace(ansi.Strip(ansi.Cut(lines[idx], start, start+width)))
		}

		if name := cell(titleStart, titleWidth); name != "" && cell(numStart, numWidth) == "" {
			lines[idx] = " " + headerStyle().Render(name)
		}
	}

	return strings.Join(lines, "\n")
}
