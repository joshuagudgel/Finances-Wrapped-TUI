package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"budget-tracker-tui/internal/types"

	"github.com/charmbracelet/lipgloss"
)

var (
	appNameStyle = lipgloss.NewStyle().Background(lipgloss.Color("99")).Padding(0, 1)

	faintStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Faint(true)

	enumeratorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("99")).MarginRight(3)

	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))

	// Edit form styles
	inactiveFieldBackgroundColor = lipgloss.Color("236")
	activeFieldBackgroundColor   = lipgloss.Color("24")
	editingFieldBackgroundColor  = lipgloss.Color("31")
	errorFieldBackgroundColor    = lipgloss.Color("124")
	activeErrorFieldBackgroundColor = lipgloss.Color("160")
	editingErrorFieldBackgroundColor = lipgloss.Color("196")

	formLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99")).Width(15)
	formFieldStyle = lipgloss.NewStyle().
			Background(inactiveFieldBackgroundColor).
			Foreground(lipgloss.Color("255")).
			Padding(0, 1).Width(30)
	activeFieldStyle = lipgloss.NewStyle().
				Background(activeFieldBackgroundColor).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1).Width(30)
	selectingFieldStyle = lipgloss.NewStyle().
				Background(editingFieldBackgroundColor).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1).Width(30)
	errorFieldStyle = lipgloss.NewStyle().
			Background(errorFieldBackgroundColor).
			Foreground(lipgloss.Color("255")).
			Padding(0, 1).Width(30)
	activeErrorFieldStyle = lipgloss.NewStyle().
				Background(activeErrorFieldBackgroundColor).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1).Width(30)
	editingErrorFieldStyle = lipgloss.NewStyle().
					Background(editingErrorFieldBackgroundColor).
					Foreground(lipgloss.Color("255")).
					Padding(0, 1).Width(30)
	errorMessageStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("9")).
				Background(errorFieldBackgroundColor).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1).Width(30)

	// Notification styles
	notificationStyle = lipgloss.NewStyle().Background(lipgloss.Color("196")).Foreground(lipgloss.Color("15")).Padding(0, 1).MarginBottom(1)
	warningStyle      = lipgloss.NewStyle().Background(lipgloss.Color("214")).Foreground(lipgloss.Color("0")).Padding(0, 1).MarginBottom(1)
	successStyle      = lipgloss.NewStyle().Background(lipgloss.Color("46")).Foreground(lipgloss.Color("0")).Padding(0, 1).MarginBottom(1)

	// Phase 4: Enhanced Category Management Styles
	formSectionStyle       = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(1).MarginBottom(1)
	helpTextStyle          = lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Italic(true).MarginTop(1)
)

// formatDateForDisplay formats a date string to MM/DD/YYYY for display
// Handles both RFC3339 timestamps (YYYY-MM-DDTHH:MM:SSZ) and ISO 8601 dates (YYYY-MM-DD)
func formatDateForDisplay(dateStr string) string {
	if dateStr == "" {
		return ""
	}

	// First try to parse as RFC3339 timestamp (YYYY-MM-DDTHH:MM:SSZ)
	if t, err := time.Parse(time.RFC3339, dateStr); err == nil {
		return t.Format("01/02/2006")
	}

	// Then try to parse as ISO 8601 date format (YYYY-MM-DD)
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		return t.Format("01/02/2006")
	}

	// If parsing fails, return original string
	return dateStr
}

// formatTimestampForDisplay formats an RFC3339 timestamp string to MM/DD/YYYY for display
func formatTimestampForDisplay(timestampStr string) string {
	if timestampStr == "" {
		return ""
	}

	// Try to parse the RFC3339 timestamp format
	if t, err := time.Parse(time.RFC3339, timestampStr); err == nil {
		return t.Format("01/02/2006")
	}

	// If parsing fails, return original string
	return timestampStr
}

func (m model) View() string {
	s := appNameStyle.Render("Finances Wrapped") + "\n\n"

	// Add multi-select indicator
	if m.isMultiSelectMode {
		s += headerStyle.Render(fmt.Sprintf("MULTI-SELECT MODE (%d selected)", len(m.selectedTxIds))) + "\n"
	}

	switch m.state {
	case menuView:
		s += menuDisplay{
			Items:     mainMenuItems,
			Layout:    menuLayoutLabelKey,
			ItemStyle: headerStyle,
		}.render()
	case listView:
		s += m.renderAllTransactionsView()
	case editView:
		if m.isSplitMode {
			s += m.renderSplitView()
		} else {
			s += m.renderNormalEditView()
		}

	case categoryView:
		s += headerStyle.Render("Category Management") + "\n\n"

		categories, _ := m.store.Categories.GetCategories()
		if len(categories) == 0 {
			s += faintStyle.Render("No categories found.") + "\n\n"
		} else {
			// Display available categories
			for i, category := range categories {
				prefix := "  "
				if i == m.categoryIndex {
					prefix = "> "
				}

				// Show category details - now just display name since Name field removed
				categoryDetails := fmt.Sprintf("%d - %s", category.Id, category.DisplayName)
				s += enumeratorStyle.Render(prefix) + categoryDetails + "\n"
			}
		}

		s += "\n" + faintStyle.Render("Up/Down: Navigate | c: Create Category | Esc: Return to menu")

	case categoryListView:
		s += m.renderCategoryListView()

	case categoryEditView:
		s += m.renderCategoryEditView()

	case categoryCreateView:
		s += m.renderCategoryEditView()

	case bankStatementMenuView:
		s += menuDisplay{
			Title:     "Bank Statement Management:",
			Items:     bankStatementMenuItems,
			Layout:    menuLayoutLabelKey,
			ItemStyle: headerStyle,
			Hints:     []hint{{Key: "Esc", Label: "Return to menu"}},
		}.render()
	case backupView:
		s += menuDisplay{
			Title:     "Snapshot Options:",
			Items:     snapshotOptionItems,
			Layout:    menuLayoutKeyLabel,
			ItemStyle: faintStyle,
			Notice:    snapshotNotice(m.snapshotMessage),
			Hints:     []hint{{Key: "Esc", Label: "Return to menu"}},
		}.render()
	case filePickerView:
		s += headerStyle.Render("Select CSV File") + "\n\n"
		s += faintStyle.Render("Current Directory: "+m.currentDir) + "\n\n"

		if len(m.dirEntries) == 0 {
			s += faintStyle.Render("No directories or CSV files found in this location.") + "\n\n"
		} else {
			// Display directory entries
			for i, entry := range m.dirEntries {
				prefix := "  "
				if i == m.fileIndex {
					prefix = "> "
				}

				// Style directories differently
				fullPath := filepath.Join(m.currentDir, entry)
				if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
					s += enumeratorStyle.Render(prefix) + headerStyle.Render(entry+"/") + "\n"
				} else {
					s += enumeratorStyle.Render(prefix) + entry + "\n"
				}
			}
		}

		s += "\n" + faintStyle.Render("Up/Down: Navigate | Enter: Select | Esc: Cancel")
	case csvTemplateView:
		s += headerStyle.Render("Select CSV Template") + "\n\n"

		templates, _ := m.store.Templates.GetCSVTemplates()
		currentDefaultTemplate := m.store.Templates.GetDefaultTemplate()
		if len(templates) == 0 {
			s += faintStyle.Render("No CSV templates found.") + "\n\n"
		} else {
			// Display available templates
			for i, template := range templates {
				prefix := "  "
				if i == m.templateIndex {
					prefix = "> "
				}

				// Show current default
				suffix := ""
				if template.Name == currentDefaultTemplate {
					suffix = " (current)"
				}

				// Show template details
				templateDetails := fmt.Sprintf("%s - Date:%d, Amount:%d, Desc:%d, Header:%v%s",
					template.Name, template.PostDateColumn, template.AmountColumn, template.DescColumn, template.HasHeader, suffix)

				s += enumeratorStyle.Render(prefix) + templateDetails + "\n"
			}
		}

		s += "\n" + faintStyle.Render("Up/Down: Navigate | Enter: Select | d: Delete | c: Create Template | Esc: Cancel")
	case createTemplateView:
		sc := screen{
			Title: "Create CSV Template",
			Body:  m.templateForm().render(),
			Hints: []hint{
				{Key: "Up/Down", Label: "Navigate"},
				{Key: "Enter/Backspace", Label: "Edit"},
				saveHint(m.templateValidationErrors),
				{Key: "Esc", Label: "Cancel"},
			},
		}
		if m.templateValidationNotification != "" {
			sc.Banner = warningStyle.Render(m.templateValidationNotification)
		}
		if m.createMessage != "" {
			sc.Notice = notice{Text: m.createMessage, Kind: noticeError}
		}
		s += sc.render()
	case bulkEditView:
		s += m.renderBulkEditView()
	case bankStatementView:
		s += headerStyle.Render("Bank Statement Import") + "\n\n"

		statements := m.store.Statements.GetStatementHistory()

		// Current configuration status
		currentTemplate := m.store.Templates.GetDefaultTemplate()
		if currentTemplate != "" {
			s += formLabelStyle.Render("CSV Template:") + " " + headerStyle.Render(currentTemplate) + " ✓\n"
		} else {
			s += formLabelStyle.Render("CSV Template:") + " " + faintStyle.Render("Not configured") + " ⚠\n"
		}

		if m.selectedFile != "" {
			s += formLabelStyle.Render("Selected File:") + " " + headerStyle.Render(filepath.Base(m.selectedFile)) + " ✓\n\n"
		} else {
			s += formLabelStyle.Render("Selected File:") + " " + faintStyle.Render("None selected") + "\n\n"
		}

		// Recent statement history (last 3)
		if len(statements) > 0 {
			s += headerStyle.Render("Recent Imports:") + "\n"
			startIdx := len(statements) - 3
			if startIdx < 0 {
				startIdx = 0
			}

			for i := startIdx; i < len(statements); i++ {
				stmt := statements[i]
				statusIcon := "✓"
				switch stmt.Status {
				case "failed":
					statusIcon = "✗"
				case "override":
					statusIcon = "⚠"
				}

				s += faintStyle.Render(fmt.Sprintf("  %s %s (%s to %s) - %d txs",
					statusIcon, stmt.Filename, stmt.PeriodStart, stmt.PeriodEnd, stmt.TxCount)) + "\n"
			}
			s += "\n"
		}

		if m.statementMessage != "" {
			if strings.Contains(m.statementMessage, "Error") {
				s += lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(m.statementMessage) + "\n\n"
			} else {
				s += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(m.statementMessage) + "\n\n"
			}
		}

		s += faintStyle.Render("t: Select Template | f: Choose File | h: Manage Statements | Esc: Menu")

	case undoConfirmView:
		s += m.renderUndoConfirmView()

	case statementOverlapView:
		s += headerStyle.Render("Import Overlap Warning") + "\n\n"

		// Display current document details
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Render(
			fmt.Sprintf("📄 Current Document: %s", m.currentImportFilename)) + "\n"
		s += faintStyle.Render(fmt.Sprintf("   Period: %s to %s",
			m.currentImportPeriodStart, m.currentImportPeriodEnd)) + "\n\n"

		// Display overlap warning
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Render(
			"⚠ This document overlaps with existing imports:") + "\n\n"

		for _, stmt := range m.overlappingStmts {
			s += faintStyle.Render(fmt.Sprintf("  • %s (%s to %s) - %d transactions",
				stmt.Filename, stmt.PeriodStart, stmt.PeriodEnd, stmt.TxCount)) + "\n"
		}

		s += "\n" + faintStyle.Render("This may create duplicate transactions in your data.") + "\n\n"

		s += faintStyle.Render("y: Import Anyway | n: Cancel Import | Esc: Cancel")

	case validationErrorView:
		s += headerStyle.Render("CSV Validation Errors") + "\n\n"

		// Display error summary
		errorCount := len(m.validationErrors)
		s += notificationStyle.Render(fmt.Sprintf(" ✗ Found %d formatting error(s) in CSV file ", errorCount)) + "\n\n"
		s += faintStyle.Render("Please fix these errors and try importing again.") + "\n\n"

		// Display errors (first 5)
		displayCount := errorCount
		if displayCount > 5 {
			displayCount = 5
		}

		s += lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("Errors (showing first %d):", displayCount)) + "\n\n"

		for i := 0; i < displayCount; i++ {
			err := m.validationErrors[i]
			lineInfo := ""
			if err.LineNumber > 0 {
				lineInfo = fmt.Sprintf("Line %d: ", err.LineNumber)
			}

			s += lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("  • ") +
				lipgloss.NewStyle().Bold(true).Render(lineInfo) +
				lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Render("["+err.Field+"]") +
				" - " + err.Message + "\n"
		}

		if errorCount > 5 {
			s += "\n" + faintStyle.Render(fmt.Sprintf("... and %d more error(s)", errorCount-5)) + "\n"
		}

		s += "\n" + faintStyle.Render("Esc: Go Back")

	case bankStatementListView:
		s += m.renderBankStatementListView()

	case bankStatementManageView:
		s += m.renderBankStatementManageView()

	case statementTransactionListView:
		s += m.renderStatementTransactionListView()

	case analyticsView:
		s += m.renderAnalyticsView()
	case snapshotNameInputView:
		s += m.renderSnapshotNameInputView()
	case snapshotSavePickerView:
		s += m.renderSnapshotSavePickerView()
	case snapshotLoadPickerView:
		s += m.renderSnapshotLoadPickerView()
	}

	return s
}

// renderBulkEditView renders the bulk edit form for the selected transactions.
func (m model) renderBulkEditView() string {
	categoryField := formField{
		Label:    "Category:",
		Value:    m.bulkCategoryValue,
		Active:   m.bulkEditField == bulkEditCategory,
		Editing:  m.isBulkSelectingCategory,
		Dropdown: true,
		Error:    m.fieldErrors["category"],
	}
	if (m.bulkCategoryIsPlaceholder || m.bulkCategoryValue == "") && !m.isBulkSelectingCategory {
		categoryField.Value = "Select category to change"
		categoryField.Placeholder = true
	}
	if m.isBulkSelectingCategory {
		categoryField.Value = "▼ Select Category"
		categoryField.OptionsLabel = "Categories"
		categoryField.Options, _ = m.categoryOptionNames()
		categoryField.Selected = m.bulkCategorySelectIndex
	}

	typeField := formField{
		Label:    "Type:",
		Value:    m.bulkTypeValue,
		Active:   m.bulkEditField == bulkEditType,
		Editing:  m.isBulkSelectingType,
		Dropdown: true,
		Options:  m.availableTypes,
		Selected: m.bulkTypeSelectIndex,
	}
	if (m.bulkTypeIsPlaceholder || m.bulkTypeValue == "") && !m.isBulkSelectingType {
		typeField.Value = "Select type to change"
		typeField.Placeholder = true
	}
	if m.isBulkSelectingType {
		typeField.Value = "▼ Select Type"
		typeField.OptionsLabel = "Types"
	}

	sc := screen{
		Title: fmt.Sprintf("Bulk Edit %d Transactions", len(m.selectedTxIds)),
		Hints: []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter/Backspace", Label: "Edit"},
			saveHint(m.hasValidationErrors),
			{Key: "Esc", Label: "Cancel"},
		},
	}
	if m.validationNotification != "" {
		sc.Banner = warningStyle.Render(m.validationNotification)
	}
	sc.Body = formDisplay{Sections: []formSection{{Fields: []formField{
		m.bulkTextField("Amount:", m.bulkAmountValue, m.bulkAmountIsPlaceholder, "Enter new amount", "amount", m.bulkEditField == bulkEditAmount, m.isBulkEditingAmount),
		m.bulkTextField("Description:", m.bulkDescriptionValue, m.bulkDescriptionIsPlaceholder, "Enter new description", "description", m.bulkEditField == bulkEditDescription, m.isBulkEditingDescription),
		m.bulkTextField("Date:", m.bulkDateValue, m.bulkDateIsPlaceholder, "Enter new date", "date", m.bulkEditField == bulkEditDate, m.isBulkEditingDate),
		categoryField,
		typeField,
	}}}}.render()
	return sc.render()
}

// bulkTextField builds a free-text bulk field, showing the placeholder until a value is entered.
func (m model) bulkTextField(label, value string, isPlaceholder bool, placeholder, errKey string, active, editing bool) formField {
	f := formField{
		Label:   label,
		Value:   value,
		Active:  active,
		Editing: editing,
		Error:   m.fieldErrors[errKey],
	}
	if isPlaceholder {
		f.Value = placeholder
		f.Placeholder = true
	}
	return f
}


func (m model) renderSplitView() string {
	amountDisplay := "$" + types.FormatAmount(m.currTransaction.Amount)
	if m.currTransaction.Amount < 0 {
		amountDisplay = "-$" + strings.TrimPrefix(types.FormatAmount(m.currTransaction.Amount), "-")
	}

	total1, _ := types.ParseAmount(m.splitAmount1)
	total2, _ := types.ParseAmount(m.splitAmount2)
	remaining, err := types.AddAmounts(m.currTransaction.Amount, -total1)
	if err == nil {
		remaining, err = types.AddAmounts(remaining, -total2)
	}
	remainingDisplay := "Remaining: amount too large"
	if err == nil {
		remainingDisplay = "Remaining: $" + types.FormatAmount(remaining)
		if remaining < 0 {
			remainingDisplay = "Remaining: -$" + strings.TrimPrefix(types.FormatAmount(remaining), "-")
		} else if remaining == 0 {
			remainingDisplay = "✓ Balanced"
		}
	}

	sc := screen{
		Title: fmt.Sprintf("Split Transaction: %s", amountDisplay),
		Hints: []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter/Backspace", Label: "Edit"},
			saveHint(m.hasValidationErrors),
			{Key: "Esc", Label: "Cancel"},
		},
	}
	if m.splitMessage != "" {
		sc.Notice = notice{Text: m.splitMessage, Kind: noticeError}
	}
	if m.validationNotification != "" {
		sc.Banner = warningStyle.Render(m.validationNotification)
	}
	sc.Body = formDisplay{
		Sections: []formSection{
			{Title: "Split 1:", Fields: m.splitFormFields(1)},
			{Title: "Split 2:", Fields: m.splitFormFields(2)},
		},
		Footer: faintStyle.Render(remainingDisplay),
	}.render()
	return sc.render()
}

// splitFormFields builds the amount, description and category fields for one split.
func (m model) splitFormFields(n int) []formField {
	amount, desc, category := m.splitAmount1, m.splitDesc1, m.splitCategory1
	amountField, descField, catField := splitAmount1Field, splitDesc1Field, splitCategory1Field
	amountEditing, amountText := m.isSplitEditingAmount1, m.splitEditingAmount1
	descEditing, descText := m.isSplitEditingDesc1, m.splitEditingDesc1
	catSelecting, catIndex := m.isSplitSelectingCategory1, m.splitCat1SelectIndex
	if n == 2 {
		amount, desc, category = m.splitAmount2, m.splitDesc2, m.splitCategory2
		amountField, descField, catField = splitAmount2Field, splitDesc2Field, splitCategory2Field
		amountEditing, amountText = m.isSplitEditingAmount2, m.splitEditingAmount2
		descEditing, descText = m.isSplitEditingDesc2, m.splitEditingDesc2
		catSelecting, catIndex = m.isSplitSelectingCategory2, m.splitCat2SelectIndex
	}

	if amountEditing && amountText != "" {
		amount = amountText
	}
	if descEditing && descText != "" {
		desc = descText
	}

	amountErr := m.fieldErrors[fmt.Sprintf("splitAmount%d", n)]
	descErr := m.fieldErrors[fmt.Sprintf("splitDesc%d", n)]
	catErr := m.fieldErrors[fmt.Sprintf("splitCategory%d", n)]

	catFieldView := formField{
		Label:    "Category:",
		Value:    category,
		Active:   m.splitField == catField,
		Editing:  catSelecting,
		Dropdown: true,
		Error:    catErr,
	}
	if catSelecting {
		catFieldView.Value = "▼ Select Category"
		catFieldView.OptionsLabel = "Categories"
		catFieldView.Options, _ = m.categoryOptionNames()
		catFieldView.Selected = catIndex
	}

	return []formField{
		{
			Label:   "Amount:",
			Value:   amount,
			Active:  m.splitField == amountField,
			Editing: amountEditing,
			Error:   amountErr,
		},
		{
			Label:   "Description:",
			Value:   desc,
			Active:  m.splitField == descField,
			Editing: descEditing,
			Error:   descErr,
		},
		catFieldView,
	}
}

func (m model) renderNormalEditView() string {
	amountValue := types.FormatAmount(m.currTransaction.Amount)
	if m.isEditingAmount && m.editingAmountStr != "" {
		amountValue = m.editingAmountStr
	}

	descValue := m.currTransaction.Description
	if m.isEditingDescription && m.editingDescStr != "" {
		descValue = m.editingDescStr
	}

	dateValue := formatDateForDisplay(m.currTransaction.Date.Format("2006-01-02"))
	if m.isEditingDate && m.editingDateStr != "" {
		dateValue = m.editingDateStr
	}

	typeSelecting := m.editField == editType && m.isSelectingType
	typeField := formField{
		Label:    "Type:",
		Value:    m.currTransaction.TransactionType,
		Active:   m.editField == editType,
		Editing:  typeSelecting,
		Dropdown: true,
		Options:  m.availableTypes,
		Selected: m.typeSelectIndex,
	}
	if typeSelecting {
		typeField.Value = "▼ Select Type"
		typeField.OptionsLabel = "Types"
	}

	categorySelecting := m.editField == editCategory && m.isSelectingCategory
	categoryField := formField{
		Label:    "Category:",
		Value:    m.getCategoryDisplayName(m.currTransaction.CategoryId),
		Active:   m.editField == editCategory,
		Editing:  categorySelecting,
		Dropdown: true,
		Error:    m.fieldErrors["category"],
	}
	if categorySelecting {
		categoryField.Value = "▼ Select Category"
		categoryField.OptionsLabel = "Categories"
		categoryField.Options, categoryField.Selected = m.categoryOptionNames()
	}

	sc := screen{
		Title: "Edit Transaction",
		Hints: []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter/Backspace", Label: "Edit"},
			saveHint(m.hasValidationErrors),
			{Key: "s", Label: "Split"},
			{Key: "Esc", Label: "Cancel"},
		},
	}
	if m.validationNotification != "" {
		sc.Banner = warningStyle.Render(m.validationNotification)
	}
	sc.Body = formDisplay{Sections: []formSection{{Fields: []formField{
		{
			Label:   "Amount:",
			Value:   amountValue,
			Active:  m.editField == editAmount,
			Editing: m.isEditingAmount,
			Error:   m.fieldErrors["amount"],
		},
		{
			Label:   "Description:",
			Value:   descValue,
			Active:  m.editField == editDescription,
			Editing: m.isEditingDescription,
			Error:   m.fieldErrors["description"],
		},
		{
			Label:   "Date:",
			Value:   dateValue,
			Active:  m.editField == editDate,
			Editing: m.isEditingDate,
			Error:   m.fieldErrors["date"],
		},
		typeField,
		categoryField,
	}}}}.render()
	return sc.render()
}

// categoryOptionNames returns the category names for the dropdown and the index of the current category.
func (m model) categoryOptionNames() ([]string, int) {
	categories, _ := m.store.Categories.GetCategories()
	names := make([]string, len(categories))
	for i, cat := range categories {
		names[i] = cat.DisplayName
	}
	return names, m.categorySelectIndex
}

// Phase 3: New Category View Rendering Methods

// renderCategoryListView renders the main category list view with enhanced styling
func (m model) renderCategoryListView() string {
	sc := screen{Title: "Category Management"}
	if m.categoryMessage != "" {
		sc.Notice = notice{Text: m.categoryMessage, Kind: m.categoryMessageKind}
	}
	sc.Hints = []hint{
		{Key: "Up/Down", Label: "Navigate"},
		{Key: "n", Label: "New"},
		{Key: "e", Label: "Edit"},
		{Key: "d", Label: "Delete"},
		{Key: "Esc", Label: "Menu"},
	}

	t := tableDisplay{
		Columns: categoryColumns,
		Empty:   "No categories found. Press 'n' to create your first category.",
	}
	if len(m.categories) == 0 {
		return m.renderTableScreen(sc, t)
	}

	topLevelCount := 0
	for _, cat := range m.categories {
		if cat.ParentId == nil {
			topLevelCount++
		}
	}
	sc.Banner = faintStyle.Render(fmt.Sprintf("Total Categories: %d (%d top-level, %d subcategories)",
		len(m.categories), topLevelCount, len(m.categories)-topLevelCount))

	// Rows follow the hierarchical order that cursor navigation uses.
	selectedId := int64(-1)
	if m.selectedCategoryIdx >= 0 && m.selectedCategoryIdx < len(m.categories) {
		selectedId = m.categories[m.selectedCategoryIdx].Id
	}
	for _, item := range m.getHierarchicalCategoryList() {
		if item.category.Id == selectedId {
			t.Cursor = len(t.Rows)
			sc.Banner += "\n" + formLabelStyle.Render("Selected:") + " " + item.category.DisplayName
		}
		t.Rows = append(t.Rows, m.categoryRow(item.category))
	}
	return m.renderTableScreen(sc, t)
}

var categoryColumns = []tableColumn{
	{Title: "Category", Width: 30},
	{Title: "Parent", Width: 30},
}

// categoryRow formats a category as a table row, showing its parent's name or "-" for top-level categories.
func (m model) categoryRow(cat types.Category) tableRow {
	parent := "-"
	if cat.ParentId != nil {
		for _, c := range m.categories {
			if c.Id == *cat.ParentId {
				parent = c.DisplayName
			}
		}
	}
	return tableRow{Cells: []tableCell{{Text: cat.DisplayName}, {Text: parent}}}
}

// renderCategoryEditView renders the category create/edit form.
func (m model) renderCategoryEditView() string {
	title := "Edit Category"
	if m.editingCategory.Id == 0 {
		title = "Create New Category"
	}

	sc := screen{
		Title: title,
		Body:  m.categoryForm().render(),
		Hints: m.categoryHints(),
	}
	if m.categoryMessage != "" {
		sc.Notice = notice{Text: m.categoryMessage, Kind: m.categoryMessageKind}
	}
	return sc.render()
}

// categoryForm builds the category sections. The parent dropdown opens in place while selecting.
func (m model) categoryForm() formDisplay {
	return formDisplay{Sections: []formSection{
		{Title: "Basic Information", Fields: []formField{
			m.categoryTextField("Display Name *:", categoryFieldDisplayName, "displayName", "Unique name for this category"),
			m.categoryColorField(),
		}},
		{Title: "Hierarchy", Fields: []formField{m.categoryParentField()}},
	}}
}

// categoryTextField builds a free-text category field, showing the buffer while it is being edited.
func (m model) categoryTextField(label string, field int, errKey, help string) formField {
	active := m.categoryActiveField == field
	editing := m.categoryEditingField && active
	f := formField{
		Label:   label,
		Value:   m.categoryFieldValues[field],
		Active:  active,
		Editing: editing,
		Error:   m.categoryFieldErrors[errKey],
	}
	if editing {
		f.Value = m.categoryEditingStr
	}
	if active && !editing {
		f.Help = help
	}
	return f
}

// categoryColorField is the colour code field. It shows a swatch once the value is a #RRGGBB colour.
func (m model) categoryColorField() formField {
	f := m.categoryTextField("Color Code:", categoryFieldColor, "color", "Hex color code (e.g., #FF5733) for visual identification")
	if v := f.Value; len(v) == 7 && v[0] == '#' {
		f.Swatch = v
	}
	return f
}

// categoryParentField shows the current parent, or the parent dropdown while selecting.
func (m model) categoryParentField() formField {
	active := m.categoryActiveField == categoryFieldParent
	f := formField{
		Label:    "Parent Category:",
		Value:    m.getCategoryParentDisplay(),
		Active:   active,
		Editing:  m.isSelectingParent,
		Dropdown: true,
		Error:    m.categoryFieldErrors["parentId"],
	}
	if active && !m.isSelectingParent {
		f.Help = "Select a parent to create a subcategory"
	}
	if m.isSelectingParent {
		parents := m.getAvailableParentCategories()
		f.Value = "▼ Select Parent Category"
		f.OptionsLabel = "Choose a parent category or select 'None' for top-level category"
		f.Options = []string{"None (Top Level Category)"}
		for _, c := range parents {
			f.Options = append(f.Options, c.DisplayName)
		}
		f.Selected = m.selectedParentIdx + 1
		if len(parents) == 0 {
			f.Help = "No other categories available as parents"
		}
	}
	return f
}

// getCategoryParentDisplay returns the current parent name, or the top-level label.
func (m model) getCategoryParentDisplay() string {
	if m.selectedParentId != nil {
		if parent := m.findCategoryById(*m.selectedParentId); parent != nil {
			return parent.DisplayName
		}
	}
	return "None (Top Level)"
}

// categoryHints lists the keys available in the current category form state.
func (m model) categoryHints() []hint {
	switch {
	case m.isSelectingParent:
		return []hint{{Key: "Up/Down", Label: "Navigate"}, {Key: "Enter", Label: "Select"}, {Key: "Esc", Label: "Cancel"}}
	case m.categoryEditingField:
		return []hint{{Key: "Type", Label: "Edit"}, {Key: "Enter", Label: "Confirm"}, {Key: "Esc", Label: "Cancel"}}
	default:
		return []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter/Backspace", Label: "Edit"},
			saveHint(m.hasValidationErrors),
			{Key: "Esc", Label: "Cancel"},
		}
	}
}

// renderAnalyticsView renders the spending analysis dashboard
func (m model) renderAnalyticsView() string {
	var s string
	s += headerStyle.Render("📊 Spending Analysis Dashboard") + "\n\n"

	// Show any error messages
	if m.analyticsMessage != "" {
		s += errorMessageStyle.Render(m.analyticsMessage) + "\n\n"
	}

	// Date range inputs
	startDateStyle := formFieldStyle
	endDateStyle := formFieldStyle

	if m.isEditingStartDate {
		startDateStyle = selectingFieldStyle
	}
	if m.isEditingEndDate {
		endDateStyle = selectingFieldStyle
	}

	s += formLabelStyle.Render("Date Range:") + "\n"
	s += "Start Date ('s'): " + "\n" + startDateStyle.Render(m.editingStartDateStr) + "\n"
	s += "End Date   ('e'): " + "\n" + endDateStyle.Render(m.editingEndDateStr) + "\n\n"

	if m.analyticsSummary != nil {
		// Summary section
		s += headerStyle.Render("💰 Summary") + "\n"
		s += fmt.Sprintf("Period: %s\n", m.analyticsSummary.DateRange)
		s += fmt.Sprintf("Total Income:    %s\n",
			successStyle.Render("$" + types.FormatAmount(m.analyticsSummary.TotalIncome)))
		s += fmt.Sprintf("Total Expenses:  %s\n",
			warningStyle.Render("$" + types.FormatAmount(m.analyticsSummary.TotalExpenses)))
		s += fmt.Sprintf("Net Amount:      %s\n",
			m.formatNetAmount(m.analyticsSummary.NetAmount))
		s += fmt.Sprintf("Transactions:    %d\n\n", m.analyticsSummary.TransactionCount)

		// Category spending table
		if len(m.categorySpending) > 0 {
			s += headerStyle.Render("📋 Category Breakdown") + "\n"
			s += m.analyticsTable.View() + "\n\n"
		} else {
			s += headerStyle.Render("📋 Category Breakdown") + "\n"
			s += faintStyle.Render("No expense data found for this period") + "\n\n"
		}
	} else {
		s += faintStyle.Render("Loading analytics data...") + "\n\n"
	}

	// Command tips at bottom like other views
	s += faintStyle.Render("s: Start Date | e: End Date | r: Refresh | Esc: Menu")

	return s
}

// formatNetAmount formats net amount with appropriate styling
func (m model) formatNetAmount(amount int64) string {
	if amount >= 0 {
		return successStyle.Render("$" + types.FormatAmount(amount))
	} else {
		return notificationStyle.Render("-$" + strings.TrimPrefix(types.FormatAmount(amount), "-"))
	}
}

// Snapshot view render methods

func (m model) renderSnapshotNameInputView() string {
	inputValue := m.snapshotName
	if m.isEditingSnapshotName {
		inputValue = m.editingSnapshotNameStr
	}

	fieldStyle := formFieldStyle
	if m.isEditingSnapshotName {
		fieldStyle = selectingFieldStyle
	}

	return screen{
		Title:  "Save Snapshot",
		Body:   faintStyle.Render("Enter snapshot name:") + "\n\n" + fieldStyle.Render(inputValue) + "\n",
		Notice: snapshotNotice(m.snapshotMessage),
		Hints:  []hint{{Key: "Enter", Label: "Continue"}, {Key: "Esc", Label: "Cancel"}},
	}.render()
}

// renderSnapshotEntries lists the current snapshot directory with a cursor marker.
// Directories are always styled the same way; styleFile styles everything else.
func (m model) renderSnapshotEntries(emptyMsg string, styleFile func(entry string) string) string {
	if len(m.snapshotDirectoryEntries) == 0 {
		return faintStyle.Render(emptyMsg) + "\n\n"
	}

	var s string
	for i, entry := range m.snapshotDirectoryEntries {
		prefix := "  "
		if i == m.snapshotFileIndex {
			prefix = "> "
		}

		fullPath := filepath.Join(m.currentSnapshotDir, entry)
		if info, err := os.Stat(fullPath); err == nil && info.IsDir() {
			s += enumeratorStyle.Render(prefix) + headerStyle.Render(entry+"/") + "\n"
		} else {
			s += enumeratorStyle.Render(prefix) + styleFile(entry) + "\n"
		}
	}
	return s + "\n"
}

func (m model) renderSnapshotSavePickerView() string {
	body := faintStyle.Render("Choose location to save snapshot:") + "\n" +
		faintStyle.Render("Current Directory: "+m.currentSnapshotDir) + "\n\n" +
		m.renderSnapshotEntries("No directories found in this location.", func(entry string) string {
			return entry
		})

	return screen{
		Title:  "Save Snapshot: " + m.snapshotName,
		Body:   body,
		Notice: snapshotNotice(m.snapshotMessage),
		Hints: []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter", Label: "Select Directory"},
			{Key: "s", Label: "Save Here"},
			{Key: "Esc", Label: "Back"},
		},
	}.render()
}

func (m model) renderSnapshotLoadPickerView() string {
	body := faintStyle.Render("Choose snapshot file to load:") + "\n" +
		faintStyle.Render("Current Directory: "+m.currentSnapshotDir) + "\n\n" +
		m.renderSnapshotEntries("No directories or .db files found in this location.", func(entry string) string {
			if strings.HasSuffix(strings.ToLower(entry), ".db") {
				return successStyle.Render(entry)
			}
			return faintStyle.Render(entry)
		})

	return screen{
		Title:  "Load Snapshot",
		Body:   body,
		Notice: snapshotNotice(m.snapshotMessage),
		Hints: []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter", Label: "Load File/Enter Directory"},
			{Key: "Esc", Label: "Back"},
		},
	}.render()
}

// renderUndoConfirmView renders the undo import confirmation view
func (m model) renderUndoConfirmView() string {
	body := lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Render(
		"⚠ This action will permanently remove all transactions from this import:") + "\n\n" +
		formLabelStyle.Render("File:") + " " + headerStyle.Render(m.undoStatementName) + "\n" +
		formLabelStyle.Render("Transactions:") + " " + headerStyle.Render(fmt.Sprintf("%d", m.undoTxCount)) + "\n\n" +
		faintStyle.Render("This action cannot be undone. Your transaction data will be modified.") + "\n"

	return screen{
		Title:  "Confirm Undo Import",
		Body:   body,
		Notice: notice{Text: m.undoMessage, Kind: noticeError},
		Hints: []hint{
			{Key: "y", Label: "Confirm Undo"},
			{Key: "n", Label: "Cancel"},
			{Key: "Esc", Label: "Cancel"},
		},
	}.render()
}

// Enhanced Bank Statement Management Views

// renderBankStatementListView renders the main bank statement management list
func (m model) renderBankStatementListView() string {
	statements := m.store.Statements.GetStatementHistory()

	sc := screen{Title: "Bank Statement Management"}
	if len(statements) == 0 {
		sc.Hints = []hint{
			{Key: "i", Label: "Import Bank Statement"},
			{Key: "Esc", Label: "Menu"},
		}
		return m.renderTableScreen(sc, tableDisplay{
			Columns: bankStatementColumns,
			Empty:   "No bank statements imported yet. Import your first bank statement to get started.",
		})
	}

	sc.Banner = faintStyle.Render(fmt.Sprintf("Total Statements: %d", len(statements)))
	if m.bankStatementListIndex >= 0 && m.bankStatementListIndex < len(statements) {
		stmt := statements[m.bankStatementListIndex]
		sc.Banner += "\n" + formLabelStyle.Render("Selected:") + " " + stmt.Filename
		if stmt.ErrorLog != "" {
			sc.Banner += "\n" + formLabelStyle.Render("Error:") + " " +
				lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(stmt.ErrorLog)
		}
	}
	if m.bankStatementListMessage != "" {
		sc.Notice = notice{Text: m.bankStatementListMessage, Kind: noticeSuccess}
	}
	sc.Hints = []hint{
		{Key: "Up/Down", Label: "Navigate"},
		{Key: "Enter", Label: "Manage"},
		{Key: "u", Label: "Quick Undo"},
		{Key: "i", Label: "Import New"},
		{Key: "Esc", Label: "Menu"},
	}

	rows := make([]tableRow, 0, len(statements))
	for _, stmt := range statements {
		rows = append(rows, bankStatementRow(stmt))
	}
	return m.renderTableScreen(sc, tableDisplay{
		Columns: bankStatementColumns,
		Rows:    rows,
		Cursor:  m.bankStatementListIndex,
	})
}

var bankStatementColumns = []tableColumn{
	{Title: "Filename", Width: 28},
	{Title: "Period", Width: 23},
	{Title: "Imported", Width: 12},
	{Title: "Txns", Width: 10},
	{Title: "Status", Width: 15},
}

// bankStatementRow formats a statement as a table row, with a status symbol and colour.
func bankStatementRow(stmt types.BankStatement) tableRow {
	statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	statusSymbol := "✓"
	statusText := stmt.Status

	switch stmt.Status {
	case "failed":
		statusSymbol = "✗"
		statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	case "undone":
		statusSymbol = "↶"
		statusStyle = faintStyle
		statusText = "undone"
	case "override":
		statusSymbol = "⚠"
		statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	}

	return tableRow{Cells: []tableCell{
		{Text: stmt.Filename},
		{Text: fmt.Sprintf("%s - %s", formatDateForDisplay(stmt.PeriodStart.Format("2006-01-02")), formatDateForDisplay(stmt.PeriodEnd.Format("2006-01-02")))},
		{Text: formatTimestampForDisplay(stmt.ImportDate.Format(time.RFC3339))},
		{Text: fmt.Sprintf("%d txns", stmt.TxCount)},
		{Text: statusSymbol + " " + statusText, Style: statusStyle},
	}}
}

// renderBankStatementManageView renders the individual statement management view
func (m model) renderBankStatementManageView() string {
	stmt, err := m.store.Statements.GetStatementById(m.selectedBankStatementId)
	if err != nil {
		return "Error: Statement not found"
	}

	var s string

	// Statement details
	s += formLabelStyle.Render("File:") + " " + stmt.Filename + "\n"
	s += formLabelStyle.Render("Period:") + " " + formatDateForDisplay(stmt.PeriodStart.Format("2006-01-02")) + " to " + formatDateForDisplay(stmt.PeriodEnd.Format("2006-01-02")) + "\n"
	s += formLabelStyle.Render("Transactions:") + " " + fmt.Sprintf("%d", stmt.TxCount) + "\n"
	templateName := m.store.Templates.GetTemplateNameById(stmt.TemplateUsed)
	if templateName == "" {
		templateName = fmt.Sprintf("Template ID: %d", stmt.TemplateUsed)
	}
	s += formLabelStyle.Render("Template:") + " " + templateName + "\n"
	s += formLabelStyle.Render("Import Date:") + " " + formatTimestampForDisplay(stmt.ImportDate.Format(time.RFC3339)) + "\n"

	// Status with color
	statusStyle := successStyle
	switch stmt.Status {
	case "failed":
		statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	case "undone":
		statusStyle = faintStyle
	case "override":
		statusStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	}
	s += formLabelStyle.Render("Status:") + " " + statusStyle.Render(stmt.Status) + "\n"

	if stmt.ErrorLog != "" {
		s += formLabelStyle.Render("Error:") + " " + lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render(stmt.ErrorLog) + "\n"
	}

	var actions string
	for i, action := range m.getAvailableActions(*stmt) {
		prefix := "  "
		if i == m.bankStatementActionIndex {
			prefix = "▶ "
		}
		actions += prefix + action + "\n"
	}

	return screen{
		Title: "Manage Statement: " + stmt.Filename,
		Body:  s + "\n" + headerStyle.Render("Available Actions:") + "\n\n" + actions,
		Hints: []hint{
			{Key: "Up/Down", Label: "Navigate"},
			{Key: "Enter", Label: "Execute"},
			{Key: "Esc", Label: "Back"},
		},
	}.render()
}

// renderAllTransactionsView renders every transaction (listView) on the shared screen frame.
func (m model) renderAllTransactionsView() string {
	sc := screen{Title: "All Transactions"}
	if m.pendingDeleteTx {
		sc.Banner = m.deletePromptBanner()
	}
	if len(m.transactions) > 0 {
		sc.Hints = m.transactionListHints("Menu")
	}
	return m.renderTransactionScreen(sc, m.transactions, m.listIndex, "Import a bank statement to view transactions.")
}

// renderStatementTransactionListView renders the filtered transaction list for a specific bank statement
func (m model) renderStatementTransactionListView() string {
	stmt, err := m.store.Statements.GetStatementById(m.currentStatementId)
	if err != nil {
		return "Error: Statement not found"
	}

	banner := faintStyle.Render(fmt.Sprintf("Period: %s to %s | %d transactions", stmt.PeriodStart.Format("2006-01-02"), stmt.PeriodEnd.Format("2006-01-02"), len(m.filteredTransactions)))
	if m.pendingDeleteTx {
		banner = m.deletePromptBanner() + "\n" + banner
	}
	sc := screen{
		Title:  "Transactions: " + stmt.Filename,
		Banner: banner,
	}
	if m.statementTxMessage != "" {
		sc.Notice = notice{Text: m.statementTxMessage, Kind: noticeSuccess}
	}
	if len(m.filteredTransactions) > 0 {
		sc.Hints = m.transactionListHints("Back")
	}
	return m.renderTransactionScreen(sc, m.filteredTransactions, m.filteredListIndex, "No transactions found for this statement.")
}

// transactionColumns is the column layout shared by every transaction table.
var transactionColumns = []tableColumn{
	{Title: "Date", Width: 12},
	{Title: "Description", Width: 40},
	{Title: "Amount", Width: 12, AlignRight: true},
	{Title: "Category", Width: 20},
	{Title: "Type", Width: 15},
}

// renderTableScreen sizes t to the window and returns sc with t as its body.
func (m model) renderTableScreen(sc screen, t tableDisplay) string {
	t.Height = tableHeight(m.windowHeight, t.MultiSelect, sc)
	sc.Body = t.render()
	return sc.render()
}

// renderTransactionScreen fills sc with a transaction table sized to the window and returns the page.
func (m model) renderTransactionScreen(sc screen, txs []types.Transaction, cursor int, empty string) string {
	return m.renderTableScreen(sc, tableDisplay{
		Columns:     transactionColumns,
		Rows:        m.transactionRows(txs),
		Cursor:      cursor,
		MultiSelect: m.isMultiSelectMode,
		Empty:       empty,
	})
}

func (m model) transactionRows(txs []types.Transaction) []tableRow {
	rows := make([]tableRow, 0, len(txs))
	for _, t := range txs {
		rows = append(rows, tableRow{
			Selected: m.selectedTxIds[t.Id],
			Cells: []tableCell{
				{Text: formatDateForDisplay(t.Date.Format("2006-01-02"))},
				{Text: t.Description},
				{Text: types.FormatAmount(t.Amount)},
				{Text: m.getCategoryDisplayName(t.CategoryId)},
				{Text: t.TransactionType},
			},
		})
	}
	return rows
}

func (m model) transactionListHints(backLabel string) []hint {
	if m.isMultiSelectMode {
		return []hint{
			{Key: "Enter", Label: "Toggle Selection"},
			{Key: "e", Label: "Edit Selected"},
			{Key: "m", Label: "Exit Multi-Select"},
			{Key: "Esc", Label: backLabel},
		}
	}
	return []hint{
		{Key: "Up/Down", Label: "Navigate"},
		{Key: "e", Label: "Edit"},
		{Key: "m", Label: "Multi-Select"},
		{Key: "d", Label: "Delete"},
		{Key: "Esc", Label: backLabel},
	}
}

func (m model) deletePromptBanner() string {
	return warningStyle.Render(fmt.Sprintf("Delete transaction: %s ($%s)? (y/n/Esc)", truncateText(m.deleteTransactionDesc, 30), m.deleteTransactionAmount))
}

// templateForm builds the CSV template form fields. Error text is keyed by field name in templateFieldErrors.
func (m model) templateForm() formDisplay {
	categoryValue := "Not specified"
	if m.isEditingTemplateCategory {
		categoryValue = m.editingTemplateCategoryStr
	} else if m.newTemplate.CategoryColumn != nil {
		categoryValue = fmt.Sprintf("%d", *m.newTemplate.CategoryColumn)
	}

	hasHeader := "No"
	if m.newTemplate.HasHeader {
		hasHeader = "Yes"
	}

	postDate := fmt.Sprintf("%d", m.newTemplate.PostDateColumn)
	if m.isEditingTemplatePostDate {
		postDate = m.editingTemplatePostDateStr
	}
	amount := fmt.Sprintf("%d", m.newTemplate.AmountColumn)
	if m.isEditingTemplateAmount {
		amount = m.editingTemplateAmountStr
	}
	desc := fmt.Sprintf("%d", m.newTemplate.DescColumn)
	if m.isEditingTemplateDesc {
		desc = m.editingTemplateDescStr
	}
	name := m.newTemplate.Name
	if m.isEditingTemplateName {
		name = m.editingTemplateNameStr
	}

	return formDisplay{Sections: []formSection{{Fields: []formField{
		{Label: "Template Name:", Value: name, Active: m.createField == templateName, Editing: m.isEditingTemplateName, Error: m.templateFieldErrors["name"]},
		{Label: "Post Date Column Index:", Value: postDate, Active: m.createField == templatePostDate, Editing: m.isEditingTemplatePostDate, Error: m.templateFieldErrors["postdate"]},
		{Label: "Amount Column Index:", Value: amount, Active: m.createField == templateAmount, Editing: m.isEditingTemplateAmount, Error: m.templateFieldErrors["amount"]},
		{Label: "Description Column Index:", Value: desc, Active: m.createField == templateDesc, Editing: m.isEditingTemplateDesc, Error: m.templateFieldErrors["description"]},
		{Label: "Category Column Index (optional):", Value: categoryValue, Active: m.createField == templateCategory, Editing: m.isEditingTemplateCategory, Error: m.templateFieldErrors["category"]},
		{Label: "Has Header:", Value: hasHeader, Active: m.createField == templateHeader},
	}}}}
}
