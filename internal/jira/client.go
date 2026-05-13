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
const searchBatchSize = 50

type Client struct {
	rest *resty.Client
}

type TicketInfo struct {
	Status string
	Title  string
}

type issueResponse struct {
	Key    string `json:"key"`
	Fields struct {
		Summary string `json:"summary"`
		Status  struct {
			Name string `json:"name"`
		} `json:"status"`
	} `json:"fields"`
}

type searchRequest struct {
	JQL        string   `json:"jql"`
	Fields     []string `json:"fields"`
	MaxResults int      `json:"maxResults"`
	StartAt    int      `json:"startAt"`
}

type searchResponse struct {
	Issues     []issueResponse `json:"issues"`
	Total      int             `json:"total"`
	MaxResults int             `json:"maxResults"`
	StartAt    int             `json:"startAt"`
}

func NewClient(cfg config.Config) *Client {
	rest := resty.New().SetTimeout(8 * time.Second).SetRetryCount(2)
	rest.SetBaseURL(strings.TrimSuffix(cfg.Jira.URL, "/"))
	rest.SetBasicAuth(cfg.Jira.Email, cfg.Jira.Token)
	rest.SetHeader("Accept", "application/json")

	return &Client{rest: rest}
}

func (c *Client) FetchTicketInfo(ticket string) (TicketInfo, error) {
	key := strings.ToUpper(strings.TrimSpace(ticket))
	if key == "" {
		return TicketInfo{}, fmt.Errorf("empty jira ticket key")
	}

	var issue issueResponse
	path := "/rest/api/3/issue/" + url.PathEscape(key)
	resp, err := c.rest.R().SetQueryParam("fields", "summary,status").SetResult(&issue).Get(path)
	if err != nil {
		return TicketInfo{}, err
	}
	if resp.IsError() {
		return TicketInfo{}, fmt.Errorf("jira issue error [%d]: %s", resp.StatusCode(), resp.Status())
	}

	status := strings.TrimSpace(issue.Fields.Status.Name)
	if status == "" {
		return TicketInfo{}, fmt.Errorf("jira issue %s has empty status", key)
	}

	return TicketInfo{
		Status: status,
		Title:  strings.TrimSpace(issue.Fields.Summary),
	}, nil
}

func (c *Client) FetchTicketInfos(tickets []string) map[string]TicketInfo {
	keys := normalizeUniqueKeys(tickets)
	infos := make(map[string]TicketInfo, len(keys))

	for i := 0; i < len(keys); i += searchBatchSize {
		end := i + searchBatchSize
		if end > len(keys) {
			end = len(keys)
		}

		batch := keys[i:end]
		batchInfos, err := c.fetchTicketInfosBatch(batch)
		if err != nil {
			c.fillInfosFromIndividualFetch(batch, infos)
			continue
		}

		for _, key := range batch {
			info, ok := batchInfos[key]
			if !ok {
				singleInfo, singleErr := c.FetchTicketInfo(key)
				if singleErr != nil {
					singleInfo = TicketInfo{Status: UnknownStatus}
				}
				info = singleInfo
			}
			if strings.TrimSpace(info.Status) == "" {
				info.Status = UnknownStatus
			}
			infos[key] = info
		}
	}

	return infos
}

func (c *Client) fillInfosFromIndividualFetch(keys []string, infos map[string]TicketInfo) {
	for _, key := range keys {
		info, err := c.FetchTicketInfo(key)
		if err != nil {
			info = TicketInfo{Status: UnknownStatus}
		}
		if strings.TrimSpace(info.Status) == "" {
			info.Status = UnknownStatus
		}
		infos[key] = info
	}
}

func normalizeUniqueKeys(tickets []string) []string {
	seen := make(map[string]struct{}, len(tickets))
	keys := make([]string, 0, len(tickets))
	for _, ticket := range tickets {
		key := strings.ToUpper(strings.TrimSpace(ticket))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	return keys
}

func buildSearchJQL(keys []string) string {
	quoted := make([]string, 0, len(keys))
	for _, key := range keys {
		safeKey := strings.ReplaceAll(key, `"`, `\"`)
		quoted = append(quoted, fmt.Sprintf(`"%s"`, safeKey))
	}
	return "key IN (" + strings.Join(quoted, ",") + ")"
}

// SearchTickets searches for Jira tickets by text query.
// Returns a map of ticket keys to their info, and the total count of results.
func (c *Client) SearchTickets(query string, maxResults int) (map[string]TicketInfo, int, error) {
	if strings.TrimSpace(query) == "" {
		return make(map[string]TicketInfo), 0, fmt.Errorf("empty search query")
	}

	// Use JQL text search: summary or description contains the query
	safeQuery := strings.ReplaceAll(query, `"`, `\"`)
	jql := fmt.Sprintf(`summary ~ "%s" OR description ~ "%s"`, safeQuery, safeQuery)

	infos := make(map[string]TicketInfo)
	startAt := 0

	for {
		var result searchResponse
		resp, err := c.rest.R().
			SetHeader("Content-Type", "application/json").
			SetBody(searchRequest{
				JQL:        jql,
				Fields:     []string{"summary", "status"},
				MaxResults: maxResults,
				StartAt:    startAt,
			}).
			SetResult(&result).
			Post("/rest/api/3/search")
		if err != nil {
			return nil, 0, err
		}
		if resp.IsError() {
			return nil, 0, fmt.Errorf("jira search error [%d]: %s", resp.StatusCode(), resp.Status())
		}

		for _, issue := range result.Issues {
			key := strings.ToUpper(strings.TrimSpace(issue.Key))
			if key == "" {
				continue
			}

			status := strings.TrimSpace(issue.Fields.Status.Name)
			if status == "" {
				status = UnknownStatus
			}

			infos[key] = TicketInfo{
				Status: status,
				Title:  strings.TrimSpace(issue.Fields.Summary),
			}
		}

		if result.Total == 0 {
			break
		}

		startAt += len(result.Issues)
		if len(result.Issues) == 0 || startAt >= result.Total {
			break
		}
	}

	return infos, len(infos), nil
}

func (c *Client) fetchTicketInfosBatch(keys []string) (map[string]TicketInfo, error) {
	infos := make(map[string]TicketInfo, len(keys))
	if len(keys) == 0 {
		return infos, nil
	}

	jql := buildSearchJQL(keys)
	startAt := 0

	for {
		var result searchResponse
		resp, err := c.rest.R().
			SetHeader("Content-Type", "application/json").
			SetBody(searchRequest{
				JQL:        jql,
				Fields:     []string{"summary", "status"},
				MaxResults: len(keys),
				StartAt:    startAt,
			}).
			SetResult(&result).
			Post("/rest/api/3/search")
		if err != nil {
			return nil, err
		}
		if resp.IsError() {
			return nil, fmt.Errorf("jira search error [%d]: %s", resp.StatusCode(), resp.Status())
		}

		for _, issue := range result.Issues {
			key := strings.ToUpper(strings.TrimSpace(issue.Key))
			if key == "" {
				continue
			}

			status := strings.TrimSpace(issue.Fields.Status.Name)
			if status == "" {
				status = UnknownStatus
			}

			infos[key] = TicketInfo{
				Status: status,
				Title:  strings.TrimSpace(issue.Fields.Summary),
			}
		}

		if result.Total == 0 {
			break
		}

		startAt += len(result.Issues)
		if len(result.Issues) == 0 || startAt >= result.Total {
			break
		}
	}

	return infos, nil
}
