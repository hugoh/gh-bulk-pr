package ui

import (
	"cmp"
	"slices"

	"github.com/hugoh/gh-bulk-pr/internal/github"
)

// ranked records the place in the search results of each of prs that has none
// yet, so that grouping can be undone.
func (m Model) ranked(prs []github.PR) Model {
	for _, pr := range prs {
		if _, ok := m.rank[keyOf(pr)]; !ok {
			m.rank[keyOf(pr)] = len(m.rank)
		}
	}

	return m
}

// ordered returns a copy of the listed PRs in search order or, if grouped,
// with each repo's PRs together, repos placed by their first search result.
func (m Model) ordered(grouped bool) []github.PR {
	prs := slices.Clone(m.prs)
	repoRank := map[string]int{}

	if grouped {
		for _, pr := range prs {
			rank := m.rank[keyOf(pr)]
			if best, ok := repoRank[pr.Repo]; !ok || rank < best {
				repoRank[pr.Repo] = rank
			}
		}
	}

	slices.SortStableFunc(prs, func(a, b github.PR) int {
		return cmp.Or(
			cmp.Compare(repoRank[a.Repo], repoRank[b.Repo]),
			cmp.Compare(m.rank[keyOf(a)], m.rank[keyOf(b)]),
		)
	})

	return prs
}

// arrange puts the list in the current order and redraws it, keeping the
// cursor on the same PR.
func (m Model) arrange(focused github.PR, hadFocus bool) Model {
	m.prs = m.ordered(m.grouped)
	m.table.SetColumns(m.columns())
	m = m.refreshRows()

	if hadFocus {
		m = m.refocus(keyOf(focused))
	}

	return m
}

func (m Model) toggleGrouping() Model {
	focused, hadFocus := m.focusedPR()
	m.grouped = !m.grouped

	return m.arrange(focused, hadFocus)
}
