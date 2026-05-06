package api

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

// ErrorResponse is returned for any API error.
type ErrorResponse struct {
	Error string `json:"error"`
}
