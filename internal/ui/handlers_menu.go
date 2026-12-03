package ui

import tea "github.com/charmbracelet/bubbletea"

// Menu view handler
func (m model) handleMenuView(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "b":
		m.state = bankStatementMenuView
	case "r":
		m.state = backupView
		m.backupMessage = ""
	case "a":
		m.state = analyticsView
		m.analyticsMessage = ""
		return m.initAnalytics()
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

// Bank statement management submenu handler
func (m model) handleBankStatementMenuView(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "i":
		m.state = bankStatementView
		m.statementMessage = ""
	case "b":
		m.state = bankStatementListView
		m.bankStatementListIndex = 0
		m.bankStatementListMessage = ""
		m.isInBankStatementActions = false
	case "c":
		m.state = categoryListView
		m.categoryMessage = ""
		m.selectedCategoryIdx = 0
		return m, m.loadCategories()
	case "t":
		m.state = listView
	case "esc":
		m.state = menuView
	}
	return m, nil
}
