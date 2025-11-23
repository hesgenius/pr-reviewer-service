package models

// ErrorResponse представляет стандартный ответ об ошибке
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail содержит код и сообщение об ошибке
type ErrorDetail struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

// TeamMemberDTO представляет члена команды в запросах/ответах API
type TeamMemberDTO struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

// TeamDTO представляет команду с участниками
type TeamDTO struct {
	TeamName string          `json:"team_name"`
	Members  []TeamMemberDTO `json:"members"`
}

// TeamResponse оборачивает данные команды для ответов
type TeamResponse struct {
	Team TeamDTO `json:"team"`
}

// UserDTO представляет данные пользователя в ответах
type UserDTO struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

// UserResponse оборачивает данные пользователя для ответов
type UserResponse struct {
	User UserDTO `json:"user"`
}

// SetIsActiveRequest представляет запрос на изменение статуса активности пользователя
type SetIsActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

// CreatePRRequest представляет запрос на создание pull request'а
type CreatePRRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

// MergePRRequest представляет запрос на слияние pull request'а
type MergePRRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

// ReassignRequest представляет запрос на переназначение ревьювера
type ReassignRequest struct {
	PullRequestID string `json:"pull_request_id"`
	OldUserID     string `json:"old_user_id"`
}

// PullRequestDTO представляет полные данные pull request'а
type PullRequestDTO struct {
	PullRequest
	AssignedReviewers []string `json:"assigned_reviewers"`
}

// PRResponse оборачивает данные pull request'а для ответов
type PRResponse struct {
	PR PullRequestDTO `json:"pr"`
}

// ReassignResponse включает ID нового ревьювера
type ReassignResponse struct {
	PR         PullRequestDTO `json:"pr"`
	ReplacedBy string         `json:"replaced_by"`
}

// PullRequestShortDTO представляет сокращенные данные PR
type PullRequestShortDTO struct {
	PullRequestID   string   `json:"pull_request_id"`
	PullRequestName string   `json:"pull_request_name"`
	AuthorID        string   `json:"author_id"`
	Status          PRStatus `json:"status"`
}

// UserReviewsResponse представляет список PR'ов, назначенных пользователю
type UserReviewsResponse struct {
	UserID       string                `json:"user_id"`
	PullRequests []PullRequestShortDTO `json:"pull_requests"`
}
