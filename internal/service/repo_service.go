package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github-repo-tracker/internal/kafka"
	"github-repo-tracker/internal/model"

	"github.com/patrickmn/go-cache"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepoService struct {
	DB          *gorm.DB
	Kafka       *kafka.Producer
	Cache       *cache.Cache
	GitHubToken string
}

func NewRepoService(db *gorm.DB, k *kafka.Producer, c *cache.Cache, ghToken string) *RepoService {
	return &RepoService{
		DB:          db,
		Kafka:       k,
		Cache:       c,
		GitHubToken: ghToken,
	}
}

func (s *RepoService) Register(ctx context.Context, owner, name string) (*model.Repository, error) {
	repo := model.Repository{
		Owner: owner,
		Name:  name,
	}

	if err := s.DB.Where("owner = ? AND name = ?", owner, name).First(&repo).Error; err == nil {
		return &repo, fmt.Errorf("repository already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err := s.DB.Create(&repo).Error; err != nil {
		return nil, err
	}

	go s.syncIssues(context.Background(), repo.ID, owner, name, true)

	return &repo, nil
}

func (s *RepoService) List() ([]model.Repository, error) {
	var repos []model.Repository
	if err := s.DB.Find(&repos).Error; err != nil {
		return nil, err
	}
	return repos, nil
}

func (s *RepoService) Sync(ctx context.Context, id uint) error {
	var repo model.Repository
	if err := s.DB.First(&repo, id).Error; err != nil {
		return err
	}

	go s.syncIssues(context.Background(), repo.ID, repo.Owner, repo.Name, false)
	return nil
}

func (s *RepoService) syncIssues(ctx context.Context, repoID uint, owner, name string, isRegistration bool) {
	issues, err := FetchGitHubIssues(owner, name, s.GitHubToken)
	if err != nil {
		fmt.Printf("Error fetching issues for %s/%s: %v\n", owner, name, err)
		return
	}

	for i := range issues {
		issues[i].RepoID = repoID
	}

	if len(issues) > 0 {
		if err := s.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "github_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"title", "state", "body", "updated_at", "closed_at", "labels"}),
		}).Create(&issues).Error; err != nil {
			fmt.Printf("Error saving issues to DB for %s/%s: %v\n", owner, name, err)
			return
		}
	}

	s.Cache.Delete(fmt.Sprintf("issues_%d", repoID))

	if isRegistration {
		s.Kafka.SendEvent(ctx, repoID, "issues_loaded", nil)
	} else {
		s.Kafka.SendEvent(ctx, repoID, "sync_success", nil)
	}
}

type IssueFilter struct {
	State     string
	Label     string
	StartDate *time.Time
	EndDate   *time.Time
}

func (s *RepoService) GetIssues(repoID uint, filter IssueFilter) ([]model.Issue, error) {
	cacheKey := fmt.Sprintf("issues_%d", repoID)

	var allIssues []model.Issue
	if val, found := s.Cache.Get(cacheKey); found {
		allIssues = val.([]model.Issue)
	} else {
		if err := s.DB.Where("repo_id = ?", repoID).Find(&allIssues).Error; err != nil {
			return nil, err
		}
		s.Cache.Set(cacheKey, allIssues, cache.DefaultExpiration)
	}

	var filtered []model.Issue
	for _, issue := range allIssues {
		if filter.State != "" && issue.State != filter.State {
			continue
		}

		if filter.Label != "" {
			found := false
			for _, l := range issue.Labels {
				if l == filter.Label {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		if filter.StartDate != nil && issue.CreatedAt.Before(*filter.StartDate) {
			continue
		}
		if filter.EndDate != nil && issue.CreatedAt.After(*filter.EndDate) {
			continue
		}

		filtered = append(filtered, issue)
	}

	return filtered, nil
}
