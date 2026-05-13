package api

// ProjectInfoDTO is detailed info for a single project, including GitLab URL.
type ProjectInfoDTO struct {
	Name       string `json:"name"`
	ID         string `json:"id"`
	GitLabPath string `json:"gitlabPath"`
	GitLabURL  string `json:"gitlabUrl"`
}

// ProjectDTO represents one available project returned by the API.
type ProjectDTO struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

// TagDTO is a single GitLab tag.
type TagDTO struct {
	Name    string `json:"name"`
	ShortID string `json:"shortId"`
}

// PatternDTO is a minor-version group pattern (e.g. "2.10.x").
type PatternDTO struct {
	Pattern string `json:"pattern"`
}

// TicketDTO is an extracted Jira ticket with its status label.
type TicketDTO struct {
	Key     string `json:"key"`
	Title   string `json:"title,omitempty"`
	Status  string `json:"status"`
	JiraURL string `json:"jiraUrl,omitempty"`
}

// WarningDTO is a commit that did not conform to the conventional commit format.
type WarningDTO struct {
	ShortID string `json:"shortId"`
	Title   string `json:"title"`
}

// AuditSummaryDTO carries contextual info about what was audited.
type AuditSummaryDTO struct {
	TagName     string `json:"tagName,omitempty"`
	PrevTagName string `json:"prevTagName,omitempty"`
	FromRef     string `json:"fromRef,omitempty"`
	ToRef       string `json:"toRef,omitempty"`
	Pattern     string `json:"pattern,omitempty"`
}

// AuditResultDTO is the full audit response sent to the frontend.
type AuditResultDTO struct {
	Summary  AuditSummaryDTO `json:"summary"`
	Tickets  []TicketDTO     `json:"tickets"`
	Warnings []WarningDTO    `json:"warnings"`
}

// JiraSearchResultDTO is the response from a Jira ticket search.
type JiraSearchResultDTO struct {
	Tickets []TicketDTO `json:"tickets"`
	Total   int         `json:"total"`
}

// CommitDTO represents a commit with its metadata
type CommitDTO struct {
	ShortID   string   `json:"shortId"`
	Title     string   `json:"title"`
	Tags      []string `json:"tags"` // versions/tags containing this commit
	GitLabURL string   `json:"gitLabUrl,omitempty"`
}

// TicketSearchResultDTO is the response when searching for a ticket by key
type TicketSearchResultDTO struct {
	Ticket  TicketDTO   `json:"ticket"`
	Commits []CommitDTO `json:"commits"`
}

// ErrorResponse is returned for any API error.
type ErrorResponse struct {
	Error string `json:"error"`
}
