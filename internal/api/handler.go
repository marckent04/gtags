package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/marckent04/gtags/internal/config"
	"github.com/marckent04/gtags/internal/gitlab"
	"github.com/marckent04/gtags/internal/jira"
	"github.com/marckent04/gtags/internal/service"
)

// Handler holds all dependencies used by the API endpoints.
type Handler struct {
	cfg          config.Config
	gitlabClient *gitlab.Client
	jiraClient   *jira.Client
}

// NewHandler creates a Handler wired to the provided config.
func NewHandler(cfg config.Config) *Handler {
	h := &Handler{
		cfg:          cfg,
		gitlabClient: gitlab.NewClient(cfg),
	}
	if cfg.JiraStatusEnabled() && cfg.JiraAuthConfigured() {
		h.jiraClient = jira.NewClient(cfg)
	}
	return h
}

// ─── helpers ────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

func projectIndex(r *http.Request) (int, bool) {
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		return 0, false
	}
	return idx, true
}

func (h *Handler) projectEncodedPath(index int) (string, bool) {
	if index < 0 || index >= len(h.cfg.AvailableProjects) {
		return "", false
	}
	p := h.cfg.AvailableProjects[index]
	base := strings.TrimSuffix(h.cfg.BaseProjectPath, "/")
	rel := strings.TrimPrefix(p.Path, "/")
	return url.PathEscape(base + "/" + rel), true
}

func (h *Handler) resolveStatuses(tickets []string) map[string]string {
	if h.jiraClient == nil {
		statuses := make(map[string]string, len(tickets))
		for _, k := range tickets {
			statuses[k] = jira.UnknownStatus
		}
		return statuses
	}
	return h.jiraClient.FetchStatuses(tickets)
}

func (h *Handler) buildTickets(tickets []string) []TicketDTO {
	statuses := h.resolveStatuses(tickets)
	dtos := make([]TicketDTO, 0, len(tickets))
	for _, key := range tickets {
		status := statuses[key]
		if strings.TrimSpace(status) == "" {
			status = jira.UnknownStatus
		}
		dto := TicketDTO{Key: key, Status: status}
		if h.cfg.JiraLinksEnabled() && h.cfg.Jira.URL != "" {
			dto.JiraURL = strings.TrimSuffix(h.cfg.Jira.URL, "/") + "/browse/" + key
		}
		dtos = append(dtos, dto)
	}
	return dtos
}

func warningDTOs(ws []service.CommitWarning) []WarningDTO {
	dtos := make([]WarningDTO, len(ws))
	for i, w := range ws {
		dtos[i] = WarningDTO{ShortID: w.ShortID, Title: w.Title}
	}
	return dtos
}

// ─── endpoints ──────────────────────────────────────────────────────────────

// GET /api/v1/projects
func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	base := strings.TrimSuffix(h.cfg.BaseProjectPath, "/")
	projects := make([]ProjectDTO, len(h.cfg.AvailableProjects))
	for i, p := range h.cfg.AvailableProjects {
		rel := strings.TrimPrefix(p.Path, "/")
		projects[i] = ProjectDTO{Index: i, Name: p.Name, ID: base + "/" + rel}
	}
	writeJSON(w, http.StatusOK, projects)
}

// GET /api/v1/projects/{index}/tags
func (h *Handler) ListTags(w http.ResponseWriter, r *http.Request) {
	index, ok := projectIndex(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid project index")
		return
	}
	encoded, ok := h.projectEncodedPath(index)
	if !ok {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	tags, err := h.gitlabClient.FetchTags(encoded)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	dtos := make([]TagDTO, len(tags))
	for i, t := range tags {
		dtos[i] = TagDTO{Name: t.Name, ShortID: t.Commit.ShortID}
	}
	writeJSON(w, http.StatusOK, dtos)
}

// GET /api/v1/projects/{index}/patterns
func (h *Handler) ListPatterns(w http.ResponseWriter, r *http.Request) {
	index, ok := projectIndex(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid project index")
		return
	}
	encoded, ok := h.projectEncodedPath(index)
	if !ok {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	tags, err := h.gitlabClient.FetchTags(encoded)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	seen := make(map[string]bool)
	var patterns []string
	for _, t := range tags {
		parts := strings.Split(t.Name, ".")
		if len(parts) >= 2 {
			p := parts[0] + "." + parts[1] + ".x"
			if !seen[p] {
				seen[p] = true
				patterns = append(patterns, p)
			}
		}
	}
	sort.Slice(patterns, func(i, j int) bool {
		maj := func(s string) (int, int) {
			parts := strings.Split(s, ".")
			if len(parts) < 2 {
				return 0, 0
			}
			a, _ := strconv.Atoi(parts[0])
			b, _ := strconv.Atoi(parts[1])
			return a, b
		}
		majI, minI := maj(patterns[i])
		majJ, minJ := maj(patterns[j])
		if majI != majJ {
			return majI > majJ
		}
		return minI > minJ
	})
	dtos := make([]PatternDTO, len(patterns))
	for i, p := range patterns {
		dtos[i] = PatternDTO{Pattern: p}
	}
	writeJSON(w, http.StatusOK, dtos)
}

// GET /api/v1/projects/{index}/audit/single?tag=xxx
func (h *Handler) AuditSingle(w http.ResponseWriter, r *http.Request) {
	index, ok := projectIndex(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid project index")
		return
	}
	encoded, ok := h.projectEncodedPath(index)
	if !ok {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	tagName := r.URL.Query().Get("tag")
	if tagName == "" {
		writeError(w, http.StatusBadRequest, "missing tag parameter")
		return
	}
	tags, err := h.gitlabClient.FetchTags(encoded)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	foundIdx := -1
	for i, t := range tags {
		if t.Name == tagName {
			foundIdx = i
			break
		}
	}
	if foundIdx == -1 {
		writeError(w, http.StatusNotFound, "tag '"+tagName+"' not found")
		return
	}
	summary := AuditSummaryDTO{TagName: tagName}
	var commits []config.Commit
	if foundIdx+1 < len(tags) {
		prevTag := tags[foundIdx+1].Name
		summary.PrevTagName = prevTag
		commits, err = h.gitlabClient.Compare(encoded, prevTag, tagName)
	} else {
		commits, err = h.gitlabClient.GetCommits(encoded, tagName)
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	result := service.ParseCommits(commits)
	writeJSON(w, http.StatusOK, AuditResultDTO{
		Summary:  summary,
		Tickets:  h.buildTickets(result.Tickets),
		Warnings: warningDTOs(result.Warnings),
	})
}

// GET /api/v1/projects/{index}/audit/compare?from=x&to=y
func (h *Handler) AuditCompare(w http.ResponseWriter, r *http.Request) {
	index, ok := projectIndex(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid project index")
		return
	}
	encoded, ok := h.projectEncodedPath(index)
	if !ok {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		writeError(w, http.StatusBadRequest, "missing from or to parameter")
		return
	}
	commits, err := h.gitlabClient.Compare(encoded, from, to)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	result := service.ParseCommits(commits)
	writeJSON(w, http.StatusOK, AuditResultDTO{
		Summary:  AuditSummaryDTO{FromRef: from, ToRef: to},
		Tickets:  h.buildTickets(result.Tickets),
		Warnings: warningDTOs(result.Warnings),
	})
}

// GET /api/v1/projects/{index}/audit/pattern?pattern=2.10.x
func (h *Handler) AuditPattern(w http.ResponseWriter, r *http.Request) {
	index, ok := projectIndex(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid project index")
		return
	}
	encoded, ok := h.projectEncodedPath(index)
	if !ok {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	pattern := r.URL.Query().Get("pattern")
	if pattern == "" {
		writeError(w, http.StatusBadRequest, "missing pattern parameter")
		return
	}
	prefix := strings.TrimSuffix(pattern, "x")
	tags, err := h.gitlabClient.FetchTags(encoded)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	var matchingTags []string
	for _, t := range tags {
		if strings.HasPrefix(t.Name, prefix) {
			matchingTags = append(matchingTags, t.Name)
		}
	}
	if len(matchingTags) == 0 {
		writeError(w, http.StatusNotFound, "no tags found for pattern '"+pattern+"'")
		return
	}
	var allCommits []config.Commit
	seen := make(map[string]bool)
	for _, tag := range matchingTags {
		commits, err := h.gitlabClient.GetCommits(encoded, tag)
		if err != nil {
			continue
		}
		for _, c := range commits {
			if !seen[c.ShortID] {
				seen[c.ShortID] = true
				allCommits = append(allCommits, c)
			}
		}
	}
	result := service.ParseCommits(allCommits)
	writeJSON(w, http.StatusOK, AuditResultDTO{
		Summary:  AuditSummaryDTO{Pattern: pattern},
		Tickets:  h.buildTickets(result.Tickets),
		Warnings: warningDTOs(result.Warnings),
	})
}
