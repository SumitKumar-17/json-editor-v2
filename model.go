package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	filename    string
	jsonData    interface{}
	cursor      int
	selectedKey string
	mode        mode
	keys        []string
	err         error
	width       int
	height      int
	textInput   textinput.Model
	currentPath []string // Path to the currently selected element
}

type mode int

const (
	navigationMode mode = iota
	editMode
	insertMode
	deleteMode
	saveMode
	helpMode
)

func newModel(filename string) model {
	// Create a text input for editing values
	ti := textinput.New()
	ti.Placeholder = "Enter value"
	ti.Focus()

	m := model{
		filename:  filename,
		mode:      navigationMode,
		cursor:    0,
		textInput: ti,
	}

	// If a filename was provided, try to load it
	if filename != "" {
		m.loadFile()
	} else {
		// Start with an empty object
		m.jsonData = make(map[string]interface{})
	}

	// Initialize keys and path
	m.updateKeys()
	m.currentPath = []string{}

	return m
}

func (m *model) updateKeys() {
	m.keys = []string{}

	// Navigate to the current path
	current := m.jsonData
	for _, key := range m.currentPath {
		switch data := current.(type) {
		case map[string]interface{}:
			if val, ok := data[key]; ok {
				current = val
			} else {
				return
			}
		case []interface{}:
			if idx := parseIndex(key); idx >= 0 && idx < len(data) {
				current = data[idx]
			} else {
				return
			}
		default:
			return
		}
	}

	// Get keys at current level
	switch data := current.(type) {
	case map[string]interface{}:
		for key := range data {
			m.keys = append(m.keys, key)
		}
	case []interface{}:
		for i := range data {
			m.keys = append(m.keys, fmt.Sprintf("[%d]", i))
		}
	}
}

func parseIndex(s string) int {
	if len(s) < 2 || s[0] != '[' || s[len(s)-1] != ']' {
		return -1
	}
	var i int
	if _, err := fmt.Sscanf(s, "[%d]", &i); err != nil {
		return -1
	}
	return i
}

func (m *model) loadFile() {
	if m.filename == "" {
		return
	}

	file, err := os.ReadFile(m.filename)
	if err != nil {
		m.err = err
		return
	}

	err = json.Unmarshal(file, &m.jsonData)
	if err != nil {
		m.err = err
		return
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle different modes
	switch m.mode {
	case editMode:
		return m.updateEdit(msg)
	case insertMode:
		return m.updateInsert(msg)
	case deleteMode:
		return m.updateDelete(msg)
	case saveMode:
		return m.updateSave(msg)
	}

	// Handle navigation mode
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "j", "down":
			m.moveDown()
		case "k", "up":
			m.moveUp()
		case "h", "left":
			m.moveOut()
		case "l", "right":
			m.moveIn()
		case "e":
			m.startEdit()
		case "i":
			m.mode = insertMode
			m.textInput.Placeholder = "Enter key name"
			m.textInput.SetValue("")
			return m, m.textInput.Focus()
		case "d":
			m.mode = deleteMode
		case "s":
			m.mode = saveMode
		case "?":
			m.mode = helpMode
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

func (m *model) moveDown() {
	if m.cursor < len(m.keys)-1 {
		m.cursor++
		m.selectedKey = m.keys[m.cursor]
	}
}

func (m *model) moveUp() {
	if m.cursor > 0 {
		m.cursor--
		m.selectedKey = m.keys[m.cursor]
	}
}

func (m *model) moveIn() {
	if m.selectedKey != "" {
		m.currentPath = append(m.currentPath, m.selectedKey)
		m.cursor = 0
		m.updateKeys()
		if len(m.keys) > 0 {
			m.selectedKey = m.keys[0]
		} else {
			m.selectedKey = ""
		}
	}
}

func (m *model) moveOut() {
	if len(m.currentPath) > 0 {
		m.currentPath = m.currentPath[:len(m.currentPath)-1]
		m.cursor = 0
		m.updateKeys()
		if len(m.keys) > 0 {
			m.selectedKey = m.keys[0]
		} else {
			m.selectedKey = ""
		}
	}
}

func (m *model) startEdit() {
	if m.selectedKey == "" {
		return
	}

	// Get the current value
	current := m.jsonData
	for _, key := range m.currentPath {
		switch data := current.(type) {
		case map[string]interface{}:
			current = data[key]
		case []interface{}:
			if idx := parseIndex(key); idx >= 0 {
				current = data[idx]
			}
		}
	}

	// Set the text input value based on the current value
	switch data := current.(type) {
	case map[string]interface{}:
		if val, ok := data[m.selectedKey]; ok {
			m.textInput.SetValue(fmt.Sprintf("%v", val))
		}
	case []interface{}:
		if idx := parseIndex(m.selectedKey); idx >= 0 && idx < len(data) {
			m.textInput.SetValue(fmt.Sprintf("%v", data[idx]))
		}
	}

	m.mode = editMode
	m.textInput.Placeholder = "Enter new value"
	m.textInput.Focus()
}

func (m model) updateEdit(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.applyEdit()
			m.mode = navigationMode
			return m, nil
		case "esc":
			m.mode = navigationMode
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m *model) applyEdit() {
	if m.selectedKey == "" {
		return
	}

	// Parse the new value
	newValue := parseValue(m.textInput.Value())

	// Navigate to the parent and update the value
	if len(m.currentPath) == 0 {
		// We're at the root level
		switch data := m.jsonData.(type) {
		case map[string]interface{}:
			data[m.selectedKey] = newValue
		case []interface{}:
			if idx := parseIndex(m.selectedKey); idx >= 0 && idx < len(data) {
				data[idx] = newValue
			}
		}
	} else {
		// Navigate to parent
		current := m.jsonData
		path := m.currentPath
		for _, key := range path[:len(path)-1] {
			switch data := current.(type) {
			case map[string]interface{}:
				current = data[key]
			case []interface{}:
				if idx := parseIndex(key); idx >= 0 {
					current = data[idx]
				}
			}
		}

		// Update the value
		switch data := current.(type) {
		case map[string]interface{}:
			data[m.selectedKey] = newValue
		case []interface{}:
			if idx := parseIndex(m.selectedKey); idx >= 0 && idx < len(data) {
				data[idx] = newValue
			}
		}
	}
}

func parseValue(s string) interface{} {
	// Try to parse as different types
	if s == "null" {
		return nil
	}
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		return s[1 : len(s)-1]
	}
	
	// Try to parse as number
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	
	// Default to string
	return s
}

func (m model) updateInsert(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			m.applyInsert()
			m.mode = navigationMode
			return m, nil
		case "esc":
			m.mode = navigationMode
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m *model) applyInsert() {
	key := m.textInput.Value()
	if key == "" {
		return
	}

	// Navigate to current level
	current := m.jsonData
	for _, pathKey := range m.currentPath {
		switch data := current.(type) {
		case map[string]interface{}:
			current = data[pathKey]
		case []interface{}:
			if idx := parseIndex(pathKey); idx >= 0 {
				current = data[idx]
			}
		}
	}

	// Add new key with empty value
	switch data := current.(type) {
	case map[string]interface{}:
		data[key] = ""
	case []interface{}:
		// For arrays, we'll add at the end
		data = append(data, "")
	}

	// Update keys
	m.updateKeys()
}

func (m model) updateDelete(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y":
			m.applyDelete()
			m.mode = navigationMode
			return m, nil
		case "n", "esc":
			m.mode = navigationMode
			return m, nil
		}
	}
	return m, nil
}

func (m *model) applyDelete() {
	if m.selectedKey == "" {
		return
	}

	// Navigate to current level
	current := m.jsonData
	for _, pathKey := range m.currentPath {
		switch data := current.(type) {
		case map[string]interface{}:
			current = data[pathKey]
		case []interface{}:
			if idx := parseIndex(pathKey); idx >= 0 {
				current = data[idx]
			}
		}
	}

	// Delete the key
	switch data := current.(type) {
	case map[string]interface{}:
		delete(data, m.selectedKey)
	case []interface{}:
		if idx := parseIndex(m.selectedKey); idx >= 0 {
			// Remove element at index
			data = append(data[:idx], data[idx+1:]...)
		}
	}

	// Update keys
	m.updateKeys()
	// Reset cursor if needed
	if m.cursor >= len(m.keys) {
		m.cursor = len(m.keys) - 1
	}
	if m.cursor >= 0 {
		m.selectedKey = m.keys[m.cursor]
	} else {
		m.selectedKey = ""
	}
}

func (m model) updateSave(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y":
			m.saveFile()
			m.mode = navigationMode
			return m, nil
		case "n", "esc":
			m.mode = navigationMode
			return m, nil
		}
	}
	return m, nil
}

func (m *model) saveFile() {
	if m.filename == "" {
		m.err = fmt.Errorf("no filename specified")
		return
	}

	// Save the file
	data, err := json.MarshalIndent(m.jsonData, "", "  ")
	if err != nil {
		m.err = err
		return
	}

	err = os.WriteFile(m.filename, data, 0644)
	if err != nil {
		m.err = err
		return
	}
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("62")).
			MarginBottom(1)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			MarginTop(1)

	keyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	selectedKeyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("212")).
				Bold(true)

	valueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			MarginTop(1)

	pathStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true)
)

func (m model) View() string {
	switch m.mode {
	case helpMode:
		return m.helpView()
	case editMode:
		return m.editView()
	case insertMode:
		return m.insertView()
	case deleteMode:
		return m.deleteView()
	case saveMode:
		return m.saveView()
	default:
		return m.navigationView()
	}
}

func (m model) navigationView() string {
	title := titleStyle.Render("JSON Editor")

	// Path display
	path := "/"
	if len(m.currentPath) > 0 {
		path = "/" + strings.Join(m.currentPath, "/")
	}
	pathDisplay := pathStyle.Render("Path: " + path)

	// Status bar
	status := statusStyle.Render(fmt.Sprintf("Navigation Mode | %s | Keys: %d | Cursor: %d",
		m.filename, len(m.keys), m.cursor))

	// Help text
	help := helpStyle.Render("j/k: navigate • h/l: in/out • e: edit • i: insert • d: delete • s: save • ?: help • q: quit")

	// JSON content
	content := ""
	if m.err != nil {
		content = fmt.Sprintf("Error: %v", m.err)
	} else {
		content = m.renderJSON(m.jsonData, 0, m.currentPath)
	}

	return fmt.Sprintf("%s\n%s\n%s\n\n%s\n%s", title, pathDisplay, content, status, help)
}

func (m model) renderJSON(data interface{}, indent int, path []string) string {
	indentStr := ""
	for i := 0; i < indent; i++ {
		indentStr += "  "
	}

	// Check if we're at the current path
	isCurrentPath := len(path) == len(m.currentPath)
	for i := 0; isCurrentPath && i < len(path) && i < len(m.currentPath); i++ {
		if path[i] != m.currentPath[i] {
			isCurrentPath = false
		}
	}

	switch val := data.(type) {
	case map[string]interface{}:
		if len(val) == 0 {
			return "{}"
		}
		result := "{\n"
		i := 0
		keys := make([]string, 0, len(val))
		for key := range val {
			keys = append(keys, key)
		}
		for _, key := range keys {
			value := val[key]
			isSelected := isCurrentPath && key == m.selectedKey
			keyDisplay := keyStyle.Render(key)
			if isSelected {
				keyDisplay = selectedKeyStyle.Render(key)
			}

			valueStr := m.renderJSON(value, indent+1, append(path, key))
			result += fmt.Sprintf("%s  %s: %s", indentStr, keyDisplay, valueStr)

			if i < len(val)-1 {
				result += ","
			}
			result += "\n"
			i++
		}
		result += indentStr + "}"
		return result
	case []interface{}:
		if len(val) == 0 {
			return "[]"
		}
		result := "[\n"
		for i, value := range val {
			key := fmt.Sprintf("[%d]", i)
			isSelected := isCurrentPath && key == m.selectedKey
			prefix := ""
			if isSelected {
				prefix = selectedKeyStyle.Render(key)
			} else {
				prefix = keyStyle.Render(key)
			}

			valueStr := m.renderJSON(value, indent+1, append(path, key))
			result += fmt.Sprintf("%s  %s: %s", indentStr, prefix, valueStr)

			if i < len(val)-1 {
				result += ","
			}
			result += "\n"
		}
		result += indentStr + "]"
		return result
	case string:
		return valueStyle.Render(fmt.Sprintf("\"%s\"", val))
	case float64:
		return valueStyle.Render(fmt.Sprintf("%g", val))
	case bool:
		return valueStyle.Render(fmt.Sprintf("%t", val))
	case nil:
		return valueStyle.Render("null")
	default:
		return valueStyle.Render(fmt.Sprintf("%v", val))
	}
}

func (m model) helpView() string {
	title := titleStyle.Render("JSON Editor - Help")
	helpText := "Navigation:\n" +
		"  j/down    Move down\n" +
		"  k/up      Move up\n" +
		"  h/left    Move out to parent\n" +
		"  l/right   Move into selected object/array\n\n" +
		"Editing:\n" +
		"  e         Edit selected value\n" +
		"  i         Insert new key/value\n" +
		"  d         Delete selected key/value\n" +
		"  s         Save to file\n\n" +
		"General:\n" +
		"  ?         Show this help\n" +
		"  q/ctrl+c  Quit\n\n" +
		"Press ESC to return to navigation mode."

	return fmt.Sprintf("%s\n%s", title, helpText)
}

func (m model) editView() string {
	title := titleStyle.Render("JSON Editor - Edit Value")
	instructions := "Enter the new value and press Enter to confirm, or ESC to cancel."
	return fmt.Sprintf("%s\n\n%s\n\n%s\n%s", title, instructions, m.textInput.View(), helpStyle.Render("Enter: confirm • Esc: cancel"))
}

func (m model) insertView() string {
	title := titleStyle.Render("JSON Editor - Insert Key")
	instructions := "Enter the new key name and press Enter to confirm, or ESC to cancel."
	return fmt.Sprintf("%s\n\n%s\n\n%s\n%s", title, instructions, m.textInput.View(), helpStyle.Render("Enter: confirm • Esc: cancel"))
}

func (m model) deleteView() string {
	title := titleStyle.Render("JSON Editor - Delete Confirmation")
	confirmation := fmt.Sprintf("Are you sure you want to delete '%s'? (y/n)", m.selectedKey)
	return fmt.Sprintf("%s\n\n%s\n\n%s", title, confirmation, helpStyle.Render("y: confirm • n: cancel"))
}

func (m model) saveView() string {
	title := titleStyle.Render("JSON Editor - Save Confirmation")
	confirmation := "Are you sure you want to save the file? (y/n)"
	return fmt.Sprintf("%s\n\n%s\n\n%s", title, confirmation, helpStyle.Render("y: confirm • n: cancel"))
}