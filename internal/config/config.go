package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	PrivateToken      string        `json:"privateToken"`
	GitlabURL         string        `json:"gitlabUrl" default:"https://gitlab.com"`
	JiraURL           string        `json:"jiraUrl"`
	EnableJiraLinks   *bool         `json:"enableJiraLinks"`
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
	json.Unmarshal(content, &cfg)
	if cfg.GitlabURL == "" {
		cfg.GitlabURL = "https://gitlab.com"
	}
	return cfg
}

func (c Config) JiraLinksEnabled() bool {
	if c.JiraURL == "" {
		return false
	}
	if c.EnableJiraLinks == nil {
		return true
	}
	return *c.EnableJiraLinks
}
