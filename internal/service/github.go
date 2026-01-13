package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github-repo-tracker/internal/model"
)

type GitHubIssue struct {
	ID     int64  `json:"id"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Body   string `json:"body"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ClosedAt  *time.Time `json:"closed_at"`

	PullRequest *struct{} `json:"pull_request,omitempty"`
}

func FetchGitHubIssues(owner, repo, token string) ([]model.Issue, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	var allIssues []model.Issue
	page := 1

	for page <= 2 {
		url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?state=all&per_page=100&page=%d", owner, repo, page)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}

		if token == "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("github api returned status: %s", resp.Status)
		}

		var ghIssues []GitHubIssue
		if err := json.NewDecoder(resp.Body).Decode(&ghIssues); err != nil {
			return nil, err
		}

		if len(ghIssues) == 0 {
			break
		}

		for _, ghi := range ghIssues {
			var labelNames []string
			for _, l := range ghi.Labels {
				labelNames = append(labelNames, l.Name)
			}

			allIssues = append(allIssues, model.Issue{
				GitHubID:  ghi.ID,
				Number:    ghi.Number,
				Title:     ghi.Title,
				State:     ghi.State,
				Body:      ghi.Body,
				Labels:    labelNames,
				CreatedAt: ghi.CreatedAt,
				UpdatedAt: ghi.UpdatedAt,
				ClosedAt:  ghi.ClosedAt,
			})
		}
		page++
	}

	return allIssues, nil
}
