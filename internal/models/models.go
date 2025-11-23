package models

import "time"

// Team - структура команды разработчиков
type Team struct {
	TeamName  string    `json:"team_name" db:"team_name"`
	CreatedAt time.Time `json:"-" db:"created_at"`
}

// User - структура члена команды
type User struct {
	UserID    string    `json:"user_id" db:"user_id"`
	Username  string    `json:"username" db:"username"`
	TeamName  string    `json:"team_name" db:"team_name"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"-" db:"created_at"`
	UpdatedAt time.Time `json:"-" db:"updated_at"`
}

// PullRequest - структура pull request'а
type PullRequest struct {
	PullRequestID   string     `json:"pull_request_id" db:"pull_request_id"`
	PullRequestName string     `json:"pull_request_name" db:"pull_request_name"`
	AuthorID        string     `json:"author_id" db:"author_id"`
	Status          PRStatus   `json:"status" db:"status"`
	CreatedAt       *time.Time `json:"createdAt,omitempty" db:"created_at"`
	MergedAt        *time.Time `json:"mergedAt,omitempty" db:"merged_at"`
}

// PRStatus представляет статус pull request'а
type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

// Reviewer - структура ревьюера pull request'а
type Reviewer struct {
	ID            int       `json:"-" db:"id"`
	PullRequestID string    `json:"-" db:"pull_request_id"`
	UserID        string    `json:"user_id" db:"user_id"`
	AssignedAt    time.Time `json:"-" db:"assigned_at"`
}

// ErrorCode представляет стандартные коды ошибок
type ErrorCode string

const (
	ErrorCodeTeamExists   ErrorCode = "TEAM_EXISTS"
	ErrorCodePRExists     ErrorCode = "PR_EXISTS"
	ErrorCodePRMerged     ErrorCode = "PR_MERGED"
	ErrorCodeNotAssigned  ErrorCode = "NOT_ASSIGNED"
	ErrorCodeNoCandidate  ErrorCode = "NO_CANDIDATE"
	ErrorCodeNotFound     ErrorCode = "NOT_FOUND"
)
