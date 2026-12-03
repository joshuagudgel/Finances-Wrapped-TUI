package ui

import tea "github.com/charmbracelet/bubbletea"

// Menu view handler: keys are resolved from mainMenuItems so each key is defined once.
func (m model) handleMenuView(key string) (tea.Model, tea.Cmd) {
	return dispatchMenuKey(mainMenuItems, key, m)
}

// Bank statement management submenu handler
func (m model) handleBankStatementMenuView(key string) (tea.Model, tea.Cmd) {
	if key == "esc" {
		m.state = menuView
		return m, nil
	}
	return dispatchMenuKey(bankStatementMenuItems, key, m)
}

func dispatchMenuKey(items []menuItem, key string, m model) (tea.Model, tea.Cmd) {
	for _, item := range items {
		if item.Key == key && item.Action != nil {
			return item.Action(m)
		}
	}
	return m, nil
}

func openBankStatementMenu(m model) (tea.Model, tea.Cmd) {
	m.state = bankStatementMenuView
	return m, nil
}

func openBackupView(m model) (tea.Model, tea.Cmd) {
	m.state = backupView
	m.backupMessage = ""
	return m, nil
}

func openAnalytics(m model) (tea.Model, tea.Cmd) {
	m.state = analyticsView
	m.analyticsMessage = ""
	return m.initAnalytics()
}

func quitApp(m model) (tea.Model, tea.Cmd) {
	return m, tea.Quit
}

func openStatementImport(m model) (tea.Model, tea.Cmd) {
	m.state = bankStatementView
	m.statementMessage = ""
	return m, nil
}

func openStatementList(m model) (tea.Model, tea.Cmd) {
	m.state = bankStatementListView
	m.bankStatementListIndex = 0
	m.bankStatementListMessage = ""
	m.isInBankStatementActions = false
	return m, nil
}

func openCategoryList(m model) (tea.Model, tea.Cmd) {
	m.state = categoryListView
	m.categoryMessage = ""
	m.selectedCategoryIdx = 0
	return m, m.loadCategories()
}

func openAllTransactions(m model) (tea.Model, tea.Cmd) {
	m.state = listView
	return m, nil
}
