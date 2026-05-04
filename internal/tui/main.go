package tui

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/go-resty/resty/v2"
	"github.com/marckent04/gtags/internal/config"
	"github.com/marckent04/gtags/internal/gitlab"
	"github.com/marckent04/gtags/internal/jira"
)

var (
	titleStyle  = lipgloss.NewStyle().MarginLeft(2).Foreground(lipgloss.Color("12")).Bold(true)
	docStyle    = lipgloss.NewStyle().Margin(1, 2)
	ticketStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	infoStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

type item struct {
	title, desc string
	id          string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type tagsMsg []config.Tag
type errMsg error
type statusResolver func([]string) map[string]string

type model struct {
	list            list.Model
	projectList     list.Model
	tagList         list.Model
	tagListInit     bool
	input           textinput.Model
	state           string
	choice          string
	config          config.Config
	client          *resty.Client
	gitlabClient    *gitlab.Client
	jiraClient      *jira.Client
	projectName     string
	projectID       string
	selectedTag     string
	results         string
	err             error
	tags            []config.Tag
	tagCache        map[string][]config.Tag // Cache tags per projectID for this session
	width           int                     // Track window dimensions
	height          int
	ticketPage      int
	ticketVersions  []string
	ticketQuery     string
	ticketPageSize  int
	jiraStatusCache map[string]string
}

func InitialModel() model {
	cfg := config.LoadConfig()

	projectItems := make([]list.Item, len(cfg.AvailableProjects))
	basePath := cfg.BaseProjectPath
	for i, p := range cfg.AvailableProjects {
		fullPath := strings.TrimSuffix(basePath, "/") + "/" + strings.TrimPrefix(p.Path, "/")
		projectItems[i] = item{
			id:    fullPath,
			title: p.Name,
			desc:  fullPath,
		}
	}
	pl := list.New(projectItems, list.NewDefaultDelegate(), 0, 0)
	pl.Title = "Select Project (Type to Filter)"

	menuItems := []list.Item{
		item{id: "single", title: "Get history for one tag", desc: "Select a tag to compare with its predecessor"},
		item{id: "pattern", title: "Get history by pattern (2.10.x)", desc: "Aggregates tickets for a specific minor version group"},
		item{id: "compare", title: "Commits between two tags", desc: "Manual range input (e.g. v1...v2)"},
		item{id: "change_project", title: "Switch Project", desc: "Back to project selection"},
		item{id: "quit", title: "Quit", desc: "Close the auditor"},
	}

	l := list.New(menuItems, list.NewDefaultDelegate(), 0, 0)
	l.Title = "GitLab Interactive Auditor"

	ti := textinput.New()
	ti.Placeholder = "Enter pattern..."
	ti.Focus()

	m := model{
		list:            l,
		projectList:     pl,
		input:           ti,
		state:           "select_project",
		config:          cfg,
		client:          resty.New().SetTimeout(10 * time.Second).SetRetryCount(3),
		gitlabClient:    gitlab.NewClient(cfg),
		tagCache:        make(map[string][]config.Tag),
		jiraStatusCache: make(map[string]string),
	}

	if cfg.JiraStatusEnabled() && cfg.JiraAuthConfigured() {
		m.jiraClient = jira.NewClient(cfg)
	}

	if cfg.GitLab.PrivateToken == "" {
		m.state = "input_token"
		m.input.Placeholder = "Enter GitLab Private Token"
	}

	return m
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) fetchTagsCmd() tea.Cmd {
	return func() tea.Msg {
		if cached, ok := m.tagCache[m.projectID]; ok {
			return tagsMsg(cached)
		}

		tags, err := m.gitlabClient.FetchTags(m.projectID)
		if err != nil {
			return errMsg(err)
		}
		return tagsMsg(tags)
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tagsMsg:
		m.tags = msg
		// Save to cache
		m.tagCache[m.projectID] = msg

		var items []list.Item

		if m.choice == "pattern" {
			patternMap := make(map[string]bool)
			var patterns []string

			for _, t := range msg {
				parts := strings.Split(t.Name, ".")
				if len(parts) >= 2 {
					p := parts[0] + "." + parts[1] + ".x"
					if !patternMap[p] {
						patternMap[p] = true
						patterns = append(patterns, p)
					}
				}
			}

			sort.Slice(patterns, func(i, j int) bool {
				parse := func(s string) (major, minor int) {
					parts := strings.Split(s, ".")
					if len(parts) < 2 {
						return 0, 0
					}
					major, _ = strconv.Atoi(parts[0])
					minor, _ = strconv.Atoi(parts[1])
					return
				}
				majI, minI := parse(patterns[i])
				majJ, minJ := parse(patterns[j])
				if majI != majJ {
					return majI > majJ
				}
				return minI > minJ
			})

			for _, p := range patterns {
				items = append(items, item{id: p, title: p, desc: "Aggregate history for this minor version"})
			}
		} else {
			for _, t := range msg {
				items = append(items, item{id: t.Name, title: t.Name, desc: "Commit: " + t.Commit.ShortID})
			}
		}

		h, v := docStyle.GetFrameSize()
		m.tagList = list.New(items, list.NewDefaultDelegate(), m.width-h, m.height-v)
		m.tagList.Title = "Select Version Pattern"
		m.tagListInit = true
		m.state = "select_tag"
		return m, nil

	case errMsg:
		m.results = fmt.Sprintf("Error: %v", msg)
		m.state = "results"
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			mod, cmd := m.handleEnter()
			return mod, cmd
		case "esc":
			if m.state == "results" || m.state == "select_tag" || m.state == "input_pattern" || m.state == "input_query" {
				m.state = "menu"
				m.results = ""
				return m, nil
			}
		}

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
		m.projectList.SetSize(msg.Width-h, msg.Height-v)
		if m.tagListInit {
			m.tagList.SetSize(msg.Width-h, msg.Height-v)
		}

	case string:
		m.results = msg
		return m, nil
	}

	var cmd tea.Cmd
	switch m.state {
	case "select_project":
		m.projectList, cmd = m.projectList.Update(msg)
		cmds = append(cmds, cmd)
	case "menu":
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
	case "select_tag":
		if m.tagListInit {
			m.tagList, cmd = m.tagList.Update(msg)
			cmds = append(cmds, cmd)
		}
	case "input_token", "input_query", "input_pattern":
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.state {
	case "input_token":
		m.config.GitLab.PrivateToken = m.input.Value()
		m.gitlabClient.SetPrivateToken(m.input.Value())
		m.input.Reset()
		m.state = "select_project"
		return m, nil

	case "select_project":
		i, ok := m.projectList.SelectedItem().(item)
		if ok {
			m.projectName = i.title
			m.projectID = url.PathEscape(i.id)
			m.state = "menu"
		}
		return m, nil

	case "menu":
		i, ok := m.list.SelectedItem().(item)
		if !ok || i.id == "quit" {
			return m, tea.Quit
		}
		if i.id == "change_project" {
			m.state = "select_project"
			return m, nil
		}
		m.choice = i.id

		if m.choice == "pattern" || m.choice == "single" {
			m.state = "fetching_tags"
			return m, m.fetchTagsCmd()
		}
		if m.choice == "find_ticket_versions" {
			m.state = "input_ticket"
			m.input.Placeholder = "Enter complete ticket name (e.g. CUS-78)"
			return m, nil
		}
		m.state = "input_query"
		m.input.Placeholder = i.desc
		return m, nil
	case "select_tag":
		if !m.tagListInit {
			return m, nil
		}
		i, ok := m.tagList.SelectedItem().(item)
		if ok {
			m.selectedTag = i.id

			if m.choice == "pattern" {
				pattern := strings.TrimSuffix(m.selectedTag, "x")
				m.results = "Searching all tags for minor version group: " + m.selectedTag + "..."
				m.state = "results"
				return m, m.fetchData("pattern:" + pattern)
			}

			m.results = "Analyzing tag..."
			m.state = "results"
			return m, m.fetchData(m.selectedTag)
		}
		return m, nil

	case "input_query":
		query := m.input.Value()
		m.input.Reset()
		m.results = "Fetching data..."
		m.state = "results"
		return m, m.fetchData(query)
	}
	return m, nil
}

func (m model) fetchData(query string) tea.Cmd {
	return func() tea.Msg {
		var output strings.Builder

		if strings.HasPrefix(query, "pattern:") {
			prefix := strings.TrimPrefix(query, "pattern:")

			// Use cached tags if available
			tagsToProcess := m.tags
			if len(tagsToProcess) == 0 {
				if cached, ok := m.tagCache[m.projectID]; ok {
					tagsToProcess = cached
				} else {
					tags, err := m.gitlabClient.FetchTags(m.projectID)
					if err != nil {
						return fmt.Sprintf("Error fetching tags: %v", err)
					}
					m.tagCache[m.projectID] = tags
					tagsToProcess = tags
				}
			}

			var matchingTags []string
			for _, t := range tagsToProcess {
				if strings.HasPrefix(t.Name, prefix) {
					matchingTags = append(matchingTags, t.Name)
				}
			}

			if len(matchingTags) == 0 {
				return fmt.Sprintf("No tags found matching prefix '%s'", prefix)
			}

			fmt.Fprintf(&output, "Found %d versions for group %sx:\n%s\n\n", len(matchingTags), prefix, strings.Join(matchingTags, ", "))

			allCommits := []config.Commit{}
			seenCommits := make(map[string]bool)

			for _, tag := range matchingTags {
				var commits []config.Commit

				commits, err := m.gitlabClient.GetCommits(m.projectID, tag)
				if err != nil {
					continue
				}
				for _, c := range commits {
					if !seenCommits[c.ShortID] {
						allCommits = append(allCommits, c)
						seenCommits[c.ShortID] = true
					}
				}
			}
			output.WriteString(processCommits(allCommits, m.config, m.resolveTicketStatuses))
			return output.String()
		}

		switch m.choice {
		case "compare":
			parts := strings.Split(query, "...")
			if len(parts) != 2 {
				return "Error: Use format ref1...ref2"
			}

			commits, err := m.gitlabClient.Compare(m.projectID, parts[0], parts[1])
			if err != nil {
				return fmt.Sprintf("Error fetching comparison: %v", err)
			}
			output.WriteString(processCommits(commits, m.config, m.resolveTicketStatuses))

		case "single":
			toTag := query
			foundIdx := -1
			for i, t := range m.tags {
				if t.Name == toTag {
					foundIdx = i
					break
				}
			}

			if foundIdx == -1 {
				return fmt.Sprintf("Error: Tag '%s' not found.", toTag)
			}

			if foundIdx+1 < len(m.tags) {
				fromTag := m.tags[foundIdx+1].Name
				fmt.Fprintf(&output, "Comparing %s with previous tag %s\n\n", toTag, fromTag)
				commits, err := m.gitlabClient.Compare(m.projectID, fromTag, toTag)
				if err != nil {
					return fmt.Sprintf("Error fetching comparison: %v", err)
				}

				output.WriteString(processCommits(commits, m.config, m.resolveTicketStatuses))
			} else {
				fmt.Fprintf(&output, "First tag detected or no predecessor found in latest 100. History for %s:\n\n", toTag)
				commits, err := m.gitlabClient.GetCommits(m.projectID, toTag)
				if err != nil {
					return fmt.Sprintf("Error fetching commits: %v", err)
				}
				output.WriteString(processCommits(commits, m.config, m.resolveTicketStatuses))
			}
		}

		return output.String()
	}
}

func (m model) View() string {
	switch m.state {
	case "input_token", "input_query", "input_pattern":
		return docStyle.Render(fmt.Sprintf(
			"%s\n\n%s\n\n%s\n\n%s",
			titleStyle.Render("GitLab Auditor"),
			infoStyle.Render("Project: "+m.projectName),
			m.input.Placeholder,
			m.input.View(),
		))

	case "fetching_tags":
		return docStyle.Render("\n  Fetching tags from GitLab...")

	case "select_project":
		return docStyle.Render(m.projectList.View())

	case "select_tag":
		if m.tagListInit {
			return docStyle.Render(m.tagList.View())
		}
		return docStyle.Render("\n  Preparing list...")

	case "results":
		return docStyle.Render(fmt.Sprintf(
			"%s\n%s\n\n%s\n\n%s",
			titleStyle.Render("Audit Results"),
			infoStyle.Render("Project: "+m.projectName),
			m.results,
			infoStyle.Render("Press ESC to return to menu"),
		))

	default:
		return docStyle.Render(m.list.View())
	}
}

func (m *model) resolveTicketStatuses(tickets []string) map[string]string {
	statuses := make(map[string]string, len(tickets))
	if len(tickets) == 0 {
		return statuses
	}

	pending := make([]string, 0, len(tickets))
	for _, ticket := range tickets {
		key := strings.ToUpper(strings.TrimSpace(ticket))
		if key == "" {
			continue
		}
		if status, ok := m.jiraStatusCache[key]; ok {
			statuses[key] = status
			continue
		}
		pending = append(pending, key)
	}

	if len(pending) == 0 {
		return statuses
	}

	if m.jiraClient == nil {
		for _, key := range pending {
			statuses[key] = jira.UnknownStatus
			m.jiraStatusCache[key] = jira.UnknownStatus
		}
		return statuses
	}

	fetched := m.jiraClient.FetchStatuses(pending)
	for _, key := range pending {
		status, ok := fetched[key]
		if !ok || strings.TrimSpace(status) == "" {
			status = jira.UnknownStatus
		}
		statuses[key] = status
		m.jiraStatusCache[key] = status
	}

	return statuses
}

func processCommits(commits []config.Commit, cfg config.Config, resolveStatuses statusResolver) string {
	var conventionalRegex = regexp.MustCompile(`^[a-z]+(?:\((?P<ticket>[A-Z-a-z-0-9-]+)\))?!?: .+$`)

	var sb strings.Builder
	ticketSet := make(map[string]bool)
	var warnings []string

	ticketIdx := conventionalRegex.SubexpIndex("ticket")

	for _, c := range commits {
		if strings.HasPrefix(c.Title, "Merge branch") {
			continue
		}

		match := conventionalRegex.FindStringSubmatch(c.Title)
		if match == nil {
			warnings = append(warnings, fmt.Sprintf("[%s] %s", c.ShortID, c.Title))
			continue
		}
		if ticketIdx != -1 && match[ticketIdx] != "" {
			ticketSet[match[ticketIdx]] = true
		}
	}

	if len(ticketSet) > 0 {
		sb.WriteString(ticketStyle.Render("🎫 TICKETS IDENTIFIED:") + "\n")
		keys := make([]string, 0, len(ticketSet))
		for k := range ticketSet {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		statuses := make(map[string]string, len(keys))
		if resolveStatuses != nil {
			statuses = resolveStatuses(keys)
		}

		for _, k := range keys {
			status := statuses[strings.ToUpper(k)]
			sb.WriteString("  - " + renderTicket(k, status, cfg) + "\n")
		}
	}

	if len(warnings) > 0 {
		sb.WriteString("\n" + warnStyle.Render("⚠️  WARNING: NON-CONVENTIONAL COMMITS:") + "\n")
		for _, w := range warnings {
			sb.WriteString("  - " + w + "\n")
		}
	}

	if len(ticketSet) == 0 && len(warnings) == 0 {
		return "No commits found in this range (or all filtered out)."
	}

	return sb.String()
}

func renderTicket(ticket, status string, cfg config.Config) string {
	ticket = strings.ToUpper(ticket)
	if strings.TrimSpace(status) == "" {
		status = jira.UnknownStatus
	}

	ticketLabel := ticket
	if !cfg.JiraLinksEnabled() {
		return fmt.Sprintf("%s [%s]", ticketLabel, status)
	}

	base := strings.TrimSuffix(cfg.Jira.URL, "/")
	if base == "" {
		return fmt.Sprintf("%s [%s]", ticketLabel, status)
	}

	jiraURL := base + "/browse/" + ticket
	ticketLabel = fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", jiraURL, ticket)
	return fmt.Sprintf("%s [%s]", ticketLabel, status)
}
