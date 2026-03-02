package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Label struct {
	Name string `json:"name"`
}

type Issue struct {
	Title     string     `json:"title"`
	CreatedAt time.Time  `json:"created_at"`
	ClosedAt  *time.Time `json:"closed_at"`
	Labels    []Label    `json:"labels"`
}

func fetchClosedIssues(owner, repo, token string) ([]Issue, error) {
	var all []Issue
	client := &http.Client{Timeout: 30 * time.Second}

	for page := 1; ; page++ {
		url := fmt.Sprintf(
			"https://api.github.com/repos/%s/%s/issues?state=closed&per_page=100&page=%d",
			owner, repo, page,
		)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("GitHub API returned %s", resp.Status)
		}

		var issues []Issue
		err = json.NewDecoder(resp.Body).Decode(&issues)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(issues) == 0 {
			break
		}
		all = append(all, issues...)
	}
	return all, nil
}
