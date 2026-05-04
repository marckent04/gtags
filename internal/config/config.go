package config

import (
	"encoding/json"
	"os"
)

type GitLabConfig struct {
	PrivateToken string `json:"privateToken"`
	URL          string `json:"url"`
}

type JiraConfig struct {
	URL          string `json:"url"`
	EnableLinks  *bool  `json:"enableLinks"`
	Email        string `json:"email"`
	Token        string `json:"token"`
	EnableStatus *bool  `json:"enableStatus"`
}

type Config struct {
	GitLab            GitLabConfig  `json:"gitlab"`
	Jira              JiraConfig    `json:"jira"`
	AvailableProjects []ProjectInfo `json:"availableProjects"`
	BaseProjectPath   string        `json:"baseProjectPath"`
}

type ProjectInfo struct {
	Name string
	Path string
}

type Commit struct {
	ShortID string `json:"short_id"`
	Title   string `json:"title"`
}

type CompareResponse struct {
	Commits []Commit `json:"commits"`
}

type Tag struct {
	Name   string `json:"name"`
	Commit Commit `json:"commit"`
}

func LoadConfig() Config {
	var cfg Config
	content, _ := os.ReadFile("gtags.json")
	_ = json.Unmarshal(content, &cfg)

	if cfg.GitLab.URL == "" {
		cfg.GitLab.URL = "https://gitlab.com"
	}
	return cfg
}

func (c Config) JiraLinksEnabled() bool {
	if c.Jira.URL == "" {
		return false
	}
	if c.Jira.EnableLinks == nil {
		return true
	}
	return *c.Jira.EnableLinks
}

func (c Config) JiraStatusEnabled() bool {
	if c.Jira.URL == "" {
		return false
	}
	if c.Jira.EnableStatus == nil {
		return true
	}
	return *c.Jira.EnableStatus
}

func (c Config) JiraAuthConfigured() bool {
	return c.Jira.URL != "" && c.Jira.Email != "" && c.Jira.Token != ""
}
