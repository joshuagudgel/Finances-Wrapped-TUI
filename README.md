# Finances-Wrapped-TUI

A CLI/TUI application made to be lightweight and run on Windows, Linux and MacOS systems.

Upload bank statements, organize transactions and generate spending summaries through a terminal user interface.

## Features

### Core Transaction Management

- **Transaction CRUD**: Create, read, update, and delete transactions with intuitive navigation
- **Multi-select Operations**: Bulk edit multiple transactions using 'm' to toggle selection and 'e' to edit
- **Split Transactions**: Divide transactions into multiple entries while preserving the original
- **Real-time Editing Validation**: Editing field validation with immediate feedback

### Bank Statement Import

- **CSV Import**: Template-based import system for various bank statement formats
- **Overlap Detection**: Automatically detect and prevent duplicate transaction imports
- **Import Templates**: Create and manage custom CSV parsing templates for different banks
- **Bank Statement Management**: Enhanced interface for managing imported statements with undo functionality

### Category Management

- **User-defined Categories**: Create and organize custom transaction categories
- **Category Hierarchy**: Support for parent-child category relationships
- **Auto-categorization**: Intelligent category suggestions based on transaction descriptions
- **Category Validation**: Ensure data integrity with category existence validation

### Analytics

- **Spending Analysis Dashboard**: Comprehensive spending insights accessible via 'a' from main menu
- **Date Range Selection**: Flexible date filtering with default to previous month for monthly workflows
- **Summary Overview**: Total income, expenses, net amount, and transaction count for selected period
- **Category Breakdown**: Detailed spending by category with amounts, percentages, and transaction counts
- **Dynamic Display**: All categories with transactions shown in responsive table layout
- **Positive Values**: Expense amounts displayed as positive values for clearer financial insights

### Data Management

- **Backup & Restore**: Save and restore transaction data to/from saved states
- **Undo Operations**: Complete undo functionality for imports and bulk operations
- **Data Persistence**: SQLite-based storage in the user's home directory
- **Amounts**: Transaction amounts are stored as integer cents; the UI and CSV imports use dollar values with up to two decimal places. Existing databases and restored older snapshots are upgraded automatically. If an old amount has fractions of a cent or exceeds the supported range, the upgrade stops without changing the database; correct the amount before retrying.
  - Audit-event JSON snapshots retain dollar-valued amounts for compatibility with existing audit history.
- **Error Handling**: Graceful error handling with user-friendly messages
- **User Preferences**: Persistent application settings for enhanced user experience
  - **Last Import Directory**: File picker remembers the last directory used for bank statement imports
  - **Smart Fallback**: If the saved directory no longer exists, finds the closest existing parent directory
  - **Automatic Saving**: Directory path saved only after successful imports
  - **Cross-Session Persistence**: Preferences persist across application restarts

### User Interface

- **Bubble Tea TUI**: Modern terminal interface with state machine architecture
- **Lipgloss Styling**: Consistent and attractive styling throughout the application
- **Field Editing**: Two-phase editing system (navigation → activation → editing)
- **Quick Actions**: Keyboard shortcuts for common operations ('i' for import, 'b' for statements, 's' for split)

### Navigation & Controls

- **Arrow Keys**: Navigate between fields and menu items
- **Enter/Backspace**: Activate field editing or modify values
- **Ctrl+S**: Save changes in edit modes
- **Esc**: Return to previous view or cancel operations
- **Quick Keys**: Single-letter shortcuts for major functions

# Project Data

Stored within the home directory under ./tui-sweet/finances-wrapped. Import CSV files from any location with the import tool after creating a CSV profile. Choose a location to save backups if you'd like to save snapshot of your app-data.

# Formatting Note

`gofmt -l` lists most files in `internal/ui` because they are committed with CRLF line endings, and gofmt expects LF. With line endings normalised to LF, those files pass gofmt. Don't reformat them to LF piecemeal; if the line endings are converted, do it across the whole repository in one change.

# Screen Migration Remaining Work

Every view is meant to render through the shared `screen` frame (`internal/ui/screen.go`), with `menuDisplay` for key-driven menus. Done so far: main menu, bank statement menu, backup menu, all transactions, statement transactions, bank statement list, undo confirm, bank statement manage, and the snapshot views. Transaction and bank statement tables use the shared `tableDisplay` (`internal/ui/table_display.go`). Still to do:

- **Category list**: done. It uses `screen` and `tableDisplay` with Category and Parent columns, listed in hierarchical order. The hierarchy indent and icons were removed. Still open: restoring a visual cue for nesting, if wanted.
- **FormDisplay**: done. `formDisplay` (`internal/ui/form_display.go`) renders edit, split, bulk edit, category create/edit, and CSV template create/edit. Forms share the hint set (Enter/Backspace to edit, Up/Down to navigate, Ctrl+S to save, which reads "fix errors first" while blocked), warning-style validation banners, and an error line on invalid fields. Category status notices carry an explicit kind. The category colour is a dot on the colour field once the value is `#RRGGBB`. Still open: the category parent dropdown's visual cue, which is not yet decided.
- **Specials**: analytics dashboard (`renderAnalyticsView`), file picker, and statement overlap views. These don't fit the table or menu shapes.
- **Verification**: add a test that `View()` starts with "Finances Wrapped" for each state, and check layouts in the running TUI. Split and bulk edit layouts have not been checked visually.

# Build Dev

go build .

# Run Dev

go run .

# Build Dist

./build.bat

# Review Audit Events

```bash
# Navigate to your data directory

# Query recent events
sqlite3 finance.db "SELECT datetime(timestamp), entity_type, entity_id, event_type, field_name, old_value, new_value, source FROM audit_events ORDER BY timestamp DESC LIMIT 10;"

# Count events by type
sqlite3 finance.db "SELECT event_type, COUNT(*) FROM audit_events GROUP BY event_type;"

# Get all transaction audit events
sqlite3 finance.db "SELECT * FROM audit_events WHERE entity_type='Transaction' ORDER BY timestamp DESC;"
```

# Run Regression Tests

```bash
# Run all category tests
go test ./internal/storage -run "TestCategory|TestGetDefault" -v

# Run all transaction tests
go test ./internal/storage -run "Test.*Transaction" -v

# Run user preferences tests
go test ./internal/storage -run "TestUserPreferences" -v

# Run validation tests
go test ./internal/validation -v

# Run all storage tests
go test ./internal/storage -v
```
