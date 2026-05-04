package jira

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/marckent04/gtags/internal/config"
)

const UnknownStatus = "unknown"

type Client struct {
	rest *resty.Client
}

type issueResponse struct {
	Fields struct {
		Status struct {
			Name string `json:"name"`
		} `json:"status"`
	} `json:"fields"`
}

func NewClient(cfg config.Config) *Client {
	rest := resty.New().SetTimeout(8 * time.Second).SetRetryCount(2)
	rest.SetBaseURL(strings.TrimSuffix(cfg.Jira.URL, "/"))
	rest.SetBasicAuth(cfg.Jira.Email, cfg.Jira.Token)
	rest.SetHeader("Accept", "application/json")

	return &Client{rest: rest}
}

func (c *Client) FetchTicketStatus(ticket string) (string, error) {
	key := strings.ToUpper(strings.TrimSpace(ticket))
	if key == "" {
		return "", fmt.Errorf("empty jira ticket key")
	}

	var issue issueResponse
	path := "/rest/api/3/issue/" + url.PathEscape(key)
	resp, err := c.rest.R().SetResult(&issue).Get(path)
	if err != nil {
		return "", err
	}
	if resp.IsError() {
		return "", fmt.Errorf("jira issue error [%d]: %s", resp.StatusCode(), resp.Status())
	}

	status := strings.TrimSpace(issue.Fields.Status.Name)
	if status == "" {
		return "", fmt.Errorf("jira issue %s has empty status", key)
	}
	return status, nil
}

func (c *Client) FetchStatuses(tickets []string) map[string]string {
	statuses := make(map[string]string, len(tickets))
	seen := make(map[string]bool, len(tickets))

	for _, ticket := range tickets {
		key := strings.ToUpper(strings.TrimSpace(ticket))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true

		status, err := c.FetchTicketStatus(key)
		if err != nil {
			statuses[key] = UnknownStatus
			continue
		}
		statuses[key] = status
	}

	return statuses
}
