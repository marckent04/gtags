// Path: internal/gitlab/client.go
// Package gitlab handles all external communication with the GitLab API.
package gitlab

import (
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/marckent04/gtags/internal/config"
)

type Client struct {
	rest *resty.Client
	cfg  config.Config
}

func NewClient(cfg config.Config) *Client {
	rest := resty.New().SetTimeout(10 * time.Second).SetRetryCount(3)
	rest.SetBaseURL(strings.TrimSuffix(cfg.GitLab.URL, "/") + "/api/v4")
	if cfg.GitLab.PrivateToken != "" {
		rest.SetHeader("PRIVATE-TOKEN", cfg.GitLab.PrivateToken)
	}

	return &Client{
		rest: rest,
		cfg:  cfg,
	}
}

func (c *Client) SetPrivateToken(token string) {
	c.cfg.GitLab.PrivateToken = token
	c.rest.SetHeader("PRIVATE-TOKEN", token)
}

// Helper to ensure projectID is properly encoded for the API
func (c *Client) getProjectPath(projectID string) string {
	// Keep already-encoded values untouched to avoid double-encoding.
	if strings.Contains(projectID, "%2F") || strings.Contains(projectID, "%2f") {
		return projectID
	}
	return url.PathEscape(projectID)
}

func (c *Client) FetchTags(projectID string) ([]config.Tag, error) {
	var tags []config.Tag
	resp, err := c.rest.R().
		SetResult(&tags).
		SetQueryParam("per_page", "100").
		Get("/projects/" + c.getProjectPath(projectID) + "/repository/tags")

	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("API Error: %s", resp.Status())
	}
	return tags, nil
}

func (c *Client) Compare(projectID, from, to string) ([]config.Commit, error) {
	var res config.CompareResponse
	path := fmt.Sprintf("/projects/%s/repository/compare", c.getProjectPath(projectID))

	resp, err := c.rest.R().SetResult(&res).SetQueryParams(map[string]string{
		"from": from,
		"to":   to,
	}).Get(path)

	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("compare error [%d]: %s", resp.StatusCode(), resp.Status())
	}
	return res.Commits, nil
}

func (c *Client) GetCommits(projectID, ref string) ([]config.Commit, error) {
	var commits []config.Commit
	path := fmt.Sprintf("/projects/%s/repository/commits", c.getProjectPath(projectID))

	resp, err := c.rest.R().SetResult(&commits).SetQueryParam("ref_name", ref).
		Get(path)

	log.Println(commits)

	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("commits error [%d]: %s", resp.StatusCode(), resp.Status())
	}
	return commits, nil
}

// SearchCommitsByMessage finds commits by message (case-insensitive, exact match)
func (c *Client) SearchCommitsByMessage(projectID, ticket string) ([]config.Commit, error) {
	var commits []config.Commit
	path := fmt.Sprintf("/projects/%s/repository/commits", c.getProjectPath(projectID))
	// GitLab API supports ?search= for commit messages
	resp, err := c.rest.R().
		SetResult(&commits).
		SetQueryParam("search", ticket).
		SetQueryParam("per_page", "100").
		Get(path)
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("commit search error [%d]: %s", resp.StatusCode(), resp.Status())
	}
	// Filter for exact (case-insensitive) match
	var filtered []config.Commit
	for _, cmt := range commits {
		if strings.EqualFold(cmt.Title, ticket) || strings.Contains(strings.ToUpper(cmt.Title), strings.ToUpper(ticket)) {
			filtered = append(filtered, cmt)
		}
	}
	return filtered, nil
}

// GetTagsForCommit returns all tags (versions) containing the given commit SHA
func (c *Client) GetTagsForCommit(projectID, sha string) ([]string, error) {
	var refs []struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	path := fmt.Sprintf("/projects/%s/repository/commits/%s/refs", c.getProjectPath(projectID), sha)
	resp, err := c.rest.R().
		SetResult(&refs).
		SetQueryParam("type", "tag").
		Get(path)
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("refs error [%d]: %s", resp.StatusCode(), resp.Status())
	}
	var tags []string
	for _, ref := range refs {
		if ref.Type == "tag" {
			tags = append(tags, ref.Name)
		}
	}
	return tags, nil
}
