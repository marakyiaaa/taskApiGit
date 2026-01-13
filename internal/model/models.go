package model

import (
	"time"
)

type Repository struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Owner     string    `gorm:"uniqueIndex:idx_owner_name" json:"owner"`
	Name      string    `gorm:"uniqueIndex:idx_owner_name" json:"name"`
	Issues    []Issue   `gorm:"foreignKey:RepoID" json:"issues,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Issue struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	RepoID    uint       `gorm:"index" json:"repo_id"`
	GitHubID  int64      `gorm:"uniqueIndex;column:github_id" json:"github_id"`
	Number    int        `json:"number"`
	Title     string     `json:"title"`
	State     string     `gorm:"index" json:"state"`
	Body      string     `json:"body"`
	Labels    []string   `gorm:"serializer:json" json:"labels"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ClosedAt  *time.Time `json:"closed_at"`
}
