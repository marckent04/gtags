package service

import (
	"regexp"
	"sort"
	"strings"

	"github.com/marckent04/gtags/internal/config"
)

var conventionalRegex = regexp.MustCompile(`^[a-z]+(?:\((?P<ticket>[A-Z-a-z-0-9-]+)\))?!?: .+$`)

// CommitWarning holds a commit that did not match the conventional commit format.
type CommitWarning struct {
	ShortID string
	Title   string
}

// AuditResult is the pure output of parsing a commit list: unique ticket keys
// (sorted) and any non-conventional commit warnings.
type AuditResult struct {
	Tickets  []string
	Warnings []CommitWarning
}

// ParseCommits extracts unique ticket keys and non-conventional commit warnings
// from a slice of commits. Merge commits are silently ignored.
func ParseCommits(commits []config.Commit) AuditResult {
	ticketIdx := conventionalRegex.SubexpIndex("ticket")
	ticketSet := make(map[string]bool)
	var warnings []CommitWarning

	for _, c := range commits {
		if strings.HasPrefix(c.Title, "Merge branch") {
			continue
		}
		match := conventionalRegex.FindStringSubmatch(c.Title)
		if match == nil {
			warnings = append(warnings, CommitWarning{ShortID: c.ShortID, Title: c.Title})
			continue
		}
		if ticketIdx != -1 && match[ticketIdx] != "" {
			ticketSet[strings.ToUpper(match[ticketIdx])] = true
		}
	}

	keys := make([]string, 0, len(ticketSet))
	for k := range ticketSet {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	return AuditResult{Tickets: keys, Warnings: warnings}
}
