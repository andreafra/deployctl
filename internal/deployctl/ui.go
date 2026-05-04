package deployctl

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const columnCount = 8

type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Left    key.Binding
	Right   key.Binding
	Select  key.Binding
	Execute key.Binding
	Refresh key.Binding
	Bump    key.Binding
	Deploy  key.Binding
	Env     key.Binding
	Search  key.Binding
	Help    key.Binding
	Quit    key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Up, k.Down, k.Left, k.Right, k.Select, k.Search, k.Execute, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right},
		{k.Select, k.Bump, k.Deploy, k.Env, k.Execute},
		{k.Refresh, k.Search, k.Help, k.Quit},
	}
}

var keys = keyMap{
	Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("up/k", "up")),
	Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("down/j", "down")),
	Left:    key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("left/h", "left")),
	Right:   key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("right/l", "right")),
	Select:  key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "select")),
	Execute: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "release")),
	Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
	Bump:    key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "bump")),
	Deploy:  key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "deploy type")),
	Env:     key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "environment")),
	Search:  key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
	Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	Quit:    key.NewBinding(key.WithKeys("q", "esc", "ctrl+c"), key.WithHelp("q/esc", "quit")),
}

type Model struct {
	root        string
	cfg         ReleaseConfig
	projects    []Project
	rows        []Row
	cursor      int
	offset      int
	column      int
	width       int
	height      int
	loading     bool
	executing   bool
	message     string
	searching   bool
	searchQuery string
	help        help.Model
	keys        keyMap
}

type scanMsg struct {
	projects []Project
	err      error
}

type releaseMsg struct {
	results map[string]releaseResult
}

type releaseResult struct {
	version string
	err     error
}

func NewModel(root string, cfg ReleaseConfig) Model {
	return Model{
		root:    root,
		cfg:     cfg,
		loading: true,
		help:    help.New(),
		keys:    keys,
		message: "scanning " + root,
	}
}

func (m Model) Init() tea.Cmd {
	return m.scanCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		m.clampViewport()
		return m, nil
	case tea.KeyMsg:
		if m.searching {
			switch msg.Type {
			case tea.KeyEsc, tea.KeyEnter:
				m.searching = false
				m.message = searchMessage(m.searchQuery, len(m.filteredRowIndices()))
				return m, nil
			case tea.KeyBackspace, tea.KeyDelete:
				m.searchQuery = removeLastRune(m.searchQuery)
				m.cursor = 0
				m.offset = 0
				m.message = searchMessage(m.searchQuery, len(m.filteredRowIndices()))
				m.clampViewport()
				return m, nil
			case tea.KeyRunes:
				if len(msg.Runes) > 0 {
					m.searchQuery += string(msg.Runes)
					m.cursor = 0
					m.offset = 0
					m.message = searchMessage(m.searchQuery, len(m.filteredRowIndices()))
					m.clampViewport()
				}
				return m, nil
			default:
				switch msg.String() {
				case "space":
					m.searchQuery += " "
					m.cursor = 0
					m.offset = 0
					m.message = searchMessage(m.searchQuery, len(m.filteredRowIndices()))
					m.clampViewport()
					return m, nil
				case "ctrl+c":
					return m, tea.Quit
				}
				return m, nil
			}
		}
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Search):
			m.searching = true
			m.searchQuery = ""
			m.cursor = 0
			m.offset = 0
			m.message = "search projects and folders"
			return m, nil
		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
			return m, nil
		case m.loading || m.executing:
			return m, nil
		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
			m.clampViewport()
		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.filteredRowIndices())-1 {
				m.cursor++
			}
			m.clampViewport()
		case key.Matches(msg, m.keys.Left):
			if m.column > 0 {
				m.column--
			}
		case key.Matches(msg, m.keys.Right):
			if m.column < columnCount-1 {
				m.column++
			}
		case key.Matches(msg, m.keys.Select):
			m.toggleCurrentSelection()
		case key.Matches(msg, m.keys.Bump):
			m.cycleCurrentBump()
		case key.Matches(msg, m.keys.Deploy):
			m.cycleCurrentDeploy()
		case key.Matches(msg, m.keys.Env):
			m.cycleCurrentEnvironment()
		case key.Matches(msg, m.keys.Refresh):
			m.loading = true
			m.message = "scanning " + m.root
			return m, m.scanCmd()
		case key.Matches(msg, m.keys.Execute):
			selected := m.selectedProjects()
			if len(selected) == 0 {
				m.message = "select at least one project before executing a release"
				return m, nil
			}
			m.executing = true
			m.markSelectedRunning()
			m.message = fmt.Sprintf("releasing %d selected project(s)", len(selected))
			return m, executeCmd(selected)
		}
	case scanMsg:
		m.loading = false
		if msg.err != nil {
			m.message = "scan failed: " + msg.err.Error()
			return m, nil
		}
		m.projects = msg.projects
		m.rows = BuildRows(m.projects)
		if len(m.rows) == 0 {
			m.cursor = 0
			m.message = "no Git/Gradle projects found under " + m.root
		} else {
			m.message = fmt.Sprintf("found %d project(s) under %s", len(m.projects), m.root)
		}
		m.clampViewport()
	case releaseMsg:
		m.executing = false
		succeeded := 0
		failed := 0
		for i := range m.projects {
			result, ok := msg.results[m.projects[i].Path]
			if !ok {
				continue
			}
			if result.err != nil {
				m.projects[i].Pipeline = "failed"
				m.projects[i].LastError = result.err.Error()
				failed++
				continue
			}
			m.projects[i].Pipeline = "pending"
			m.projects[i].LastError = ""
			m.projects[i].CurrentVersion = result.version
			m.projects[i].NextVersion, _ = BumpVersion(result.version, m.projects[i].Bump)
			m.projects[i].GitStatus = GitStatus(m.projects[i].Path)
			succeeded++
		}
		m.message = fmt.Sprintf("release finished: %d succeeded, %d failed", succeeded, failed)
	}

	return m, nil
}

func (m Model) View() string {
	var b strings.Builder
	title := titleStyle.Render(truncate("deployctl", m.width))
	root := mutedStyle.Render(truncate(m.root, remainingWidth(m.width, lipgloss.Width("deployctl "))))
	b.WriteString(title)
	b.WriteString(" ")
	b.WriteString(root)
	b.WriteString("\n")

	if m.searching || m.searchQuery != "" {
		b.WriteString(searchStyle.Render(truncate(m.searchPrompt(), m.width)))
		b.WriteString("\n")
	}

	if m.loading {
		b.WriteString(statusStyle.Render(truncate(m.message, m.width)))
		b.WriteString("\n\n")
		b.WriteString(m.renderShortcutFooter())
		return b.String()
	}

	b.WriteString(m.renderTable())
	b.WriteString("\n")
	if m.message != "" {
		b.WriteString(statusStyle.Render(truncate(m.message, m.width)))
		b.WriteString("\n")
	}
	if detail := m.currentDetail(); detail != "" {
		b.WriteString(errorStyle.Render(truncate(detail, m.width)))
		b.WriteString("\n")
	}
	b.WriteString(m.renderShortcutFooter())
	return b.String()
}

func (m Model) renderTable() string {
	widths := m.columnWidths()
	headers := []string{"Project", "Git", "Current", "Bump", "Next", "Deploy", "Env", "CI"}

	var b strings.Builder
	for col, header := range headers {
		b.WriteString(headerStyle.Width(widths[col]).Render(header))
	}
	b.WriteString("\n")

	visible := m.visibleRows()
	if len(visible) == 0 {
		b.WriteString(mutedStyle.Render("no matching rows"))
		return b.String()
	}
	for visibleIndex, rowIndex := range visible {
		row := m.rows[rowIndex]
		values := m.rowValues(row)
		for col, value := range values {
			style := cellStyle
			if visibleIndex == m.cursor {
				style = rowStyle
			}
			accent := m.cellColorFor(row, col, value)
			b.WriteString(m.renderCell(style, value, widths[col], visibleIndex == m.cursor && col == m.column, accent))
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m Model) renderCell(style lipgloss.Style, value string, width int, focused bool, accent lipgloss.Color) string {
	value = truncate(value, width)
	if focused {
		style = focusedCellStyle
	}
	if accent != "" {
		style = style.Foreground(accent)
	}
	return style.Width(width).Render(value)
}

func (m Model) rowValues(row Row) []string {
	switch row.Kind {
	case FolderRow:
		return []string{m.folderLabel(row), "", "", "", "", "", "", ""}
	default:
		project := m.projects[row.ProjectIndex]
		return []string{
			m.projectLabel(row, project),
			project.GitStatus,
			project.CurrentVersion,
			string(project.Bump),
			project.NextVersion,
			string(project.Deploy),
			string(project.RapidPreset),
			project.Pipeline,
		}
	}
}

func (m Model) currentRow() (Row, bool) {
	filtered := m.filteredRowIndices()
	if len(filtered) == 0 || m.cursor < 0 || m.cursor >= len(filtered) {
		return Row{}, false
	}
	return m.rows[filtered[m.cursor]], true
}

func (m Model) searchPrompt() string {
	if m.searching {
		return "search: /" + m.searchQuery
	}
	return "search: /" + m.searchQuery
}

func (m Model) filteredRowIndices() []int {
	query := strings.ToLower(strings.TrimSpace(m.searchQuery))
	if query == "" {
		indices := make([]int, len(m.rows))
		for i := range m.rows {
			indices[i] = i
		}
		return indices
	}

	matches := make([]int, 0, len(m.rows))
	for i, row := range m.rows {
		if m.rowMatchesQuery(row, query) {
			matches = append(matches, i)
		}
	}
	return matches
}

func (m Model) rowMatchesQuery(row Row, query string) bool {
	if strings.Contains(strings.ToLower(row.Name), query) || strings.Contains(strings.ToLower(row.RelPath), query) {
		return true
	}
	if row.Kind != ProjectRow {
		return false
	}

	project := m.projects[row.ProjectIndex]
	fields := []string{
		project.Name,
		project.RelPath,
		project.GitStatus,
		project.CurrentVersion,
		project.NextVersion,
		string(project.Bump),
		string(project.Deploy),
		string(project.RapidPreset),
		project.Pipeline,
		project.LastError,
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}
	return false
}

func removeLastRune(value string) string {
	runes := []rune(value)
	if len(runes) == 0 {
		return ""
	}
	return string(runes[:len(runes)-1])
}

func searchMessage(query string, matches int) string {
	query = strings.TrimSpace(query)
	if query == "" {
		return fmt.Sprintf("search cleared: %d matching row(s)", matches)
	}
	return fmt.Sprintf("%d matching row(s) for %q", matches, query)
}

func (m Model) cellColorFor(row Row, col int, value string) lipgloss.Color {
	switch row.Kind {
	case FolderRow:
		if col == 0 {
			switch folderSelectionState(row.RelPath, m.projects) {
			case selectionComplete:
				return greenColor
			case selectionPartial:
				return yellowColor
			default:
				return redColor
			}
		}
		return ""
	}

	switch col {
	case 0:
		if m.projects[row.ProjectIndex].Selected {
			return greenColor
		}
	case 1:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "clean":
			return greenColor
		case "dirty":
			return redColor
		default:
			return yellowColor
		}
	case 2:
		return ""
	case 4:
		if value == "" || strings.EqualFold(value, "unknown") {
			return yellowColor
		}
		return greenColor
	case 3:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case string(BumpPatch):
			return greenColor
		case string(BumpMinor):
			return yellowColor
		case string(BumpMajor):
			return redColor
		}
	case 5:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case string(DeployRapid):
			return greenColor
		case string(DeployOfficial):
			return yellowColor
		}
	case 6:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case string(RapidPresetTest):
			return yellowColor
		case string(RapidPresetDev):
			return greenColor
		case string(RapidPresetProd):
			return redColor
		default:
			return grayColor
		}
	case 7:
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "success", "passed", "done":
			return greenColor
		case "failed", "error", "canceled":
			return redColor
		case "running", "pending", "created", "preparing", "waiting_for_resource", "manual", "scheduled":
			return yellowColor
		case "skipped", "n/a", "idle":
			return grayColor
		default:
			return grayColor
		}
	}

	return ""
}

func (m Model) folderLabel(row Row) string {
	state := "[ ]"
	selected, total := m.folderSelection(row.RelPath)
	if total > 0 && selected == total {
		state = "[x]"
	} else if selected > 0 {
		state = "[-]"
	}
	return indent(row.Depth) + state + " " + row.Name + string(filepath.Separator)
}

func (m Model) projectLabel(row Row, project Project) string {
	state := "[ ]"
	if project.Selected {
		state = "[x]"
	}
	return indent(row.Depth) + state + " " + row.Name
}

func (m Model) currentDetail() string {
	row, ok := m.currentRow()
	if !ok {
		return ""
	}
	if row.Kind != ProjectRow {
		return ""
	}
	project := m.projects[row.ProjectIndex]
	if project.LastError == "" {
		if project.PipelineURL != "" {
			return "pipeline: " + project.Pipeline + " " + project.PipelineURL
		}
		return ""
	}
	return project.Name + ": " + project.LastError
}

func (m Model) renderShortcutFooter() string {
	lines := []string{
		"Navigate: Up/Down or j/k move rows | Left/Right or h/l move columns",
		"Search: / filters rows by project or folder text",
		"Edit: Space selects project or folder | b cycles patch/minor/major | d cycles rapid/official | e cycles test/dev/prod per project",
		"Actions: Enter releases selected projects | r refreshes scan | ? toggles compact/full help | q/Esc quits",
	}
	if m.help.ShowAll {
		lines = append(lines,
			"Release flow: each project carries its own rapid preset and pushes the matching GitLab CI variable | official tags v<version>, pushes, then pushes tags",
			"Selection: choosing a folder selects or deselects every project nested under it",
		)
	}
	contentWidth := m.width
	if contentWidth <= 0 {
		contentWidth = 120
	}
	footerLines := make([]string, 0, len(lines))
	for _, line := range lines {
		footerLines = append(footerLines, truncate(line, contentWidth))
	}
	return footerStyle.Width(contentWidth).Render(strings.Join(footerLines, "\n"))
}

type selectionState int

const (
	selectionEmpty selectionState = iota
	selectionPartial
	selectionComplete
)

func (m *Model) toggleCurrentSelection() {
	row, ok := m.currentRow()
	if !ok {
		return
	}
	if row.Kind == ProjectRow {
		project := &m.projects[row.ProjectIndex]
		project.Selected = !project.Selected
		return
	}

	selected, total := m.folderSelection(row.RelPath)
	next := selected != total
	for i := range m.projects {
		if projectUnderFolder(m.projects[i], row.RelPath) {
			m.projects[i].Selected = next
		}
	}
}

func (m *Model) cycleCurrentBump() {
	row, ok := m.currentRow()
	if !ok {
		return
	}
	if row.Kind != ProjectRow {
		return
	}
	project := &m.projects[row.ProjectIndex]
	project.Bump = project.Bump.Next()
	if next, err := BumpVersion(project.CurrentVersion, project.Bump); err == nil {
		project.NextVersion = next
	}
}

func (m *Model) cycleCurrentDeploy() {
	row, ok := m.currentRow()
	if !ok {
		return
	}
	if row.Kind != ProjectRow {
		return
	}
	project := &m.projects[row.ProjectIndex]
	project.Deploy = project.Deploy.Next()
}

func (m *Model) cycleCurrentEnvironment() {
	row, ok := m.currentRow()
	if !ok {
		return
	}
	if row.Kind == ProjectRow {
		project := &m.projects[row.ProjectIndex]
		project.RapidPreset = project.RapidPreset.Next()
		return
	}

	for i := range m.projects {
		if projectUnderFolder(m.projects[i], row.RelPath) {
			m.projects[i].RapidPreset = m.projects[i].RapidPreset.Next()
		}
	}
}

func (m *Model) markSelectedRunning() {
	for i := range m.projects {
		if m.projects[i].Selected {
			m.projects[i].Pipeline = "running"
			m.projects[i].LastError = ""
		}
	}
}

func (m Model) selectedProjects() []Project {
	selected := make([]Project, 0)
	for _, project := range m.projects {
		if project.Selected {
			selected = append(selected, project)
		}
	}
	return selected
}

func (m Model) folderSelection(folder string) (int, int) {
	selected := 0
	total := 0
	for _, project := range m.projects {
		if !projectUnderFolder(project, folder) {
			continue
		}
		total++
		if project.Selected {
			selected++
		}
	}
	return selected, total
}

func (m *Model) clampViewport() {
	filtered := m.filteredRowIndices()
	if len(filtered) == 0 {
		m.offset = 0
		m.cursor = 0
		return
	}
	if m.cursor >= len(filtered) {
		m.cursor = len(filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	page := m.pageSize()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+page {
		m.offset = m.cursor - page + 1
	}
	maxOffset := len(filtered) - page
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m Model) visibleRows() []int {
	filtered := m.filteredRowIndices()
	page := m.pageSize()
	end := m.offset + page
	if end > len(filtered) {
		end = len(filtered)
	}
	visible := make([]int, 0, end-m.offset)
	for i := m.offset; i < end; i++ {
		visible = append(visible, filtered[i])
	}
	return visible
}

func (m Model) pageSize() int {
	reserved := m.fixedLayoutHeight()
	if m.height <= reserved {
		return 1
	}
	return m.height - reserved
}

func (m Model) fixedLayoutHeight() int {
	lines := 0

	lines++ // title
	if m.searching || m.searchQuery != "" {
		lines++
	}

	if m.loading {
		lines++ // status
		lines++ // blank line before footer
		return lines + lipgloss.Height(m.renderShortcutFooter())
	}

	lines++ // table header
	lines++ // separator after table
	if m.message != "" {
		lines++
	}
	if m.currentDetail() != "" {
		lines++
	}

	return lines + lipgloss.Height(m.renderShortcutFooter())
}

func (m Model) columnWidths() []int {
	total := m.width
	if total <= 0 {
		total = 120
	}
	if total < 80 {
		total = 80
	}

	widths := []int{0, 12, 15, 9, 14, 13, 12, 12}
	minFirst := m.targetFirstColumnWidth()
	paddingAllowance := columnCount * 2
	spare := total - paddingAllowance
	for _, width := range widths[1:] {
		spare -= width
	}
	if spare < minFirst {
		reduction := minFirst - spare
		shrinkable := []int{2, 4, 5, 6, 7, 1, 3}
		minimums := map[int]int{
			1: 9,
			2: 9,
			3: 7,
			4: 10,
			5: 10,
			6: 9,
			7: 9,
		}
		for reduction > 0 {
			progress := false
			for _, idx := range shrinkable {
				if widths[idx] > minimums[idx] {
					widths[idx]--
					reduction--
					progress = true
					if reduction == 0 {
						break
					}
				}
			}
			if !progress {
				break
			}
		}
		spare = total - paddingAllowance
		for _, width := range widths[1:] {
			spare -= width
		}
	}
	if spare < minFirst {
		spare = minFirst
	}
	widths[0] = spare
	return widths
}

func (m Model) targetFirstColumnWidth() int {
	longestName := 0
	for _, project := range m.projects {
		if width := lipgloss.Width(project.Name); width > longestName {
			longestName = width
		}
	}
	if longestName == 0 {
		longestName = 18
	}

	// Include a small buffer for the selection marker and a little breathing room,
	// but keep the column from growing much wider than the longest project name.
	target := longestName + 6
	maxTarget := longestName + 10
	if target > maxTarget {
		target = maxTarget
	}
	if target < 24 {
		target = 24
	}
	return target
}

func (m Model) scanCmd() tea.Cmd {
	previous := make(map[string]Project, len(m.projects))
	for _, project := range m.projects {
		previous[project.Path] = project
	}
	root := m.root
	cfg := m.cfg
	return func() tea.Msg {
		projects, err := ScanProjects(root, previous, cfg)
		return scanMsg{projects: projects, err: err}
	}
}

func executeCmd(projects []Project) tea.Cmd {
	return func() tea.Msg {
		results := make(map[string]releaseResult, len(projects))
		for _, project := range projects {
			err := ReleaseProject(project)
			results[project.Path] = releaseResult{version: project.NextVersion, err: err}
		}
		return releaseMsg{results: results}
	}
}

func projectUnderFolder(project Project, folder string) bool {
	relDir := project.RelDir()
	if relDir == folder {
		return true
	}
	prefix := folder + string(filepath.Separator)
	return strings.HasPrefix(relDir, prefix)
}

func folderSelectionState(folder string, projects []Project) selectionState {
	selected := 0
	total := 0
	for _, project := range projects {
		if !projectUnderFolder(project, folder) {
			continue
		}
		total++
		if project.Selected {
			selected++
		}
	}
	switch {
	case total == 0 || selected == 0:
		return selectionEmpty
	case selected == total:
		return selectionComplete
	default:
		return selectionPartial
	}
}

func indent(depth int) string {
	if depth <= 0 {
		return ""
	}
	return strings.Repeat("  ", depth)
}

func truncate(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if width <= 1 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	return string(runes[:width-1]) + "…"
}

func remainingWidth(total, used int) int {
	if total <= 0 {
		return 0
	}
	if used >= total {
		return 0
	}
	return total - used
}

var (
	titleStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	mutedStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	statusStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	searchStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	errorStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	footerStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("244")).Border(lipgloss.NormalBorder(), true, false, false, false).BorderForeground(lipgloss.Color("238")).PaddingTop(1)
	headerStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("229")).Background(lipgloss.Color("236")).Padding(0, 1)
	cellStyle        = lipgloss.NewStyle().Padding(0, 1)
	rowStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("238")).Padding(0, 1)
	focusedCellStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("16")).Background(lipgloss.Color("220")).Padding(0, 1)
	redColor         = lipgloss.Color("203")
	yellowColor      = lipgloss.Color("227")
	greenColor       = lipgloss.Color("42")
	grayColor        = lipgloss.Color("245")
)
