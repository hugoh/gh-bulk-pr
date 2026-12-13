package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/hugoh/gh-bulk-pr/internal/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func repoPR(repo string, number int) github.PR {
	return github.PR{Repo: repo, Number: number, Detailed: true}
}

func numbers(prs []github.PR) []int {
	out := make([]int, len(prs))
	for i, pr := range prs {
		out[i] = pr.Number
	}

	return out
}

func mixedModel() Model {
	m := loadedModel()

	return m.handleSearchDone(searchDoneMsg{
		query: m.query,
		PRs: []github.PR{
			repoPR(testRepoB, 1), repoPR(testRepoA, 2), repoPR(testRepoB, 3), repoPR(testRepoA, 4),
		},
	})
}

func TestGroupByRepo_TogglesBackToSearchOrder(t *testing.T) {
	t.Parallel()

	m, _ := mixedModel().handleListKeyByString("R")
	assert.Equal(t, []int{1, 3, 2, 4}, numbers(m.prs))
	assert.Equal(t, "#3", m.table.Rows()[2][2], "row 0 is the heading")

	m, _ = m.handleListKeyByString("R")
	assert.Equal(t, []int{1, 2, 3, 4}, numbers(m.prs))
}

func TestGroupByRepo_KeepsFocusAndSelection(t *testing.T) {
	t.Parallel()

	m := mixedModel()
	m.table.SetCursor(2)
	m.selected[prKey{testRepoA, 4}] = true

	m, _ = m.handleListKeyByString("R")

	focused, _ := m.focusedPR()
	assert.Equal(t, 3, focused.Number)
	assert.Equal(t, []int{4}, numbers(m.selectedPRs()))
}

func TestGroupByRepo_NextPageJoinsItsGroup(t *testing.T) {
	t.Parallel()

	m, _ := mixedModel().handleListKeyByString("R")
	m.table.SetCursor(4)

	m = m.handleSearchDone(searchDoneMsg{
		id: m.searchID, query: m.query, more: true,
		PRs: []github.PR{repoPR(testRepoB, 5)},
	})

	assert.Equal(t, []int{1, 3, 5, 2, 4}, numbers(m.prs))
	focused, _ := m.focusedPR()
	assert.Equal(t, 2, focused.Number)
	assert.Equal(t, []int{1, 2, 3, 4, 5}, numbers(m.cache[m.query].PRs))
}

func TestGroupByRepo_CachedResultsKeepSearchOrder(t *testing.T) {
	t.Parallel()

	m, _ := mixedModel().handleListKeyByString("R")
	query := m.query

	m, _ = m.runQuery("is:closed is:pr")
	m, _ = m.runQuery(query)
	assert.Equal(t, []int{1, 3, 2, 4}, numbers(m.prs))

	m, _ = m.handleListKeyByString("R")
	assert.Equal(t, []int{1, 2, 3, 4}, numbers(m.prs))
}

func focusedNumber(m Model) int {
	pr, _ := m.focusedPR()

	return pr.Number
}

func TestGroupByRepo_HeadingPerRepo(t *testing.T) {
	t.Parallel()

	m, _ := mixedModel().handleListKeyByString("R")

	require.Len(t, m.table.Rows(), 6)
	view := ansi.Strip(m.viewString())
	assert.Regexp(t, `(?m)^ `+testRepoB+`\s*$`, view)
	assert.Regexp(t, `(?m)^ `+testRepoA+`\s*$`, view)
	assert.Equal(t, 1, strings.Count(view, testRepoA), "rows don't repeat the heading")
	assert.Contains(t, view, "1 of 4")
}

func TestGroupByRepo_CursorSkipsHeadings(t *testing.T) {
	t.Parallel()

	m, _ := mixedModel().handleListKeyByString("R")
	assert.Equal(t, 1, focusedNumber(m))

	for _, step := range []struct {
		key  string
		want int
	}{{"k", 1}, {"j", 3}, {"j", 2}, {"k", 3}, {"G", 4}, {"g", 1}} {
		m, _ = m.handleListKeyByString(step.key)
		assert.Equal(t, step.want, focusedNumber(m), "after %s", step.key)
	}
}

func TestGroupByRepo_SelectAdvancesPastHeading(t *testing.T) {
	t.Parallel()

	m, _ := mixedModel().handleListKeyByString("R")
	m, _ = m.handleListKeyByString("j")
	m, _ = m.handleListKeyByString("x")

	assert.Equal(t, 2, focusedNumber(m))
}

func TestGroupByRepo_TopHeadingStaysVisible(t *testing.T) {
	t.Parallel()

	prs := make([]github.PR, 40)
	for i := range prs {
		prs[i] = repoPR(testRepoA, i+1)
	}

	m := loadedModel().handleSearchDone(searchDoneMsg{PRs: prs})
	m, _ = m.handleListKeyByString("R")
	m, _ = m.handleListKeyByString("G")
	m, _ = m.handleListKeyByString("g")

	assert.Equal(t, 1, focusedNumber(m))
	assert.Contains(t, ansi.Strip(m.viewString()), testRepoA)
}
