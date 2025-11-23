package repository

import (
	"database/sql"
	"errors"
	"math/rand"
	"pr-reviewer-service/internal/models"
	"time"
)

// PRRepository обрабатывает операции с pull request'ами в БД
type PRRepository struct {
	db *sql.DB
}

// NewPRRepository создает новый репозиторий PR
func NewPRRepository(db *sql.DB) *PRRepository {
	return &PRRepository{db: db}
}

// CreatePR создает новый pull request и назначает ревьюверов
func (r *PRRepository) CreatePR(pr models.CreatePRRequest, reviewers []string) (*models.PullRequestDTO, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Проверка на сущестование PR
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)", pr.PullRequestID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("PR_EXISTS")
	}

	// Вставляем PR
	var createdAt time.Time
	err = tx.QueryRow(`
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, models.PRStatusOpen).Scan(&createdAt)

	if err != nil {
		return nil, err
	}

	// Назначаем ревьюверов
	for _, reviewerID := range reviewers {
		_, err = tx.Exec(`
			INSERT INTO reviewers (pull_request_id, user_id)
			VALUES ($1, $2)
		`, pr.PullRequestID, reviewerID)
		if err != nil {
			return nil, err
		}
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return &models.PullRequestDTO{
		PullRequest: models.PullRequest{
			PullRequestID:   pr.PullRequestID,
			PullRequestName: pr.PullRequestName,
			AuthorID:        pr.AuthorID,
			Status:          models.PRStatusOpen,
			CreatedAt:       &createdAt,
		},
		AssignedReviewers: reviewers,
	}, nil
}

// GetPR получает pull request с его ревьюверами
func (r *PRRepository) GetPR(prID string) (*models.PullRequestDTO, error) {
	var pr models.PullRequest
	err := r.db.QueryRow(`
		SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		FROM pull_requests
		WHERE pull_request_id = $1
	`, prID).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.MergedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}

	// Получаем ревьюверов
	reviewers, err := r.GetReviewers(prID)
	if err != nil {
		return nil, err
	}

	return &models.PullRequestDTO{
		PullRequest:       pr,
		AssignedReviewers: reviewers,
	}, nil
}

// GetReviewers получает список ревьюверов для PR
func (r *PRRepository) GetReviewers(prID string) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT user_id
		FROM reviewers
		WHERE pull_request_id = $1
		ORDER BY assigned_at
	`, prID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, err
		}
		reviewers = append(reviewers, userID)
	}

	return reviewers, nil
}

// MergePR отмечает PR как merged
func (r *PRRepository) MergePR(prID string) (*models.PullRequestDTO, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Проверерка на наличие PR
	var status models.PRStatus
	err = tx.QueryRow("SELECT status FROM pull_requests WHERE pull_request_id = $1", prID).Scan(&status)
	if err == sql.ErrNoRows {
		return nil, errors.New("NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}

	// Если merge уже выполнен, просто возвращаем текущее состояние
	if status == models.PRStatusMerged {
		return r.GetPR(prID)
	}

	// Обновляем статус на merged
	_, err = tx.Exec(`
		UPDATE pull_requests
		SET status = $1, merged_at = CURRENT_TIMESTAMP
		WHERE pull_request_id = $2
	`, models.PRStatusMerged, prID)

	if err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetPR(prID)
}

// ReassignReviewer заменяет одного ревьювера на другого
func (r *PRRepository) ReassignReviewer(prID, oldUserID, newUserID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверка статуса PR
	var status models.PRStatus
	err = tx.QueryRow("SELECT status FROM pull_requests WHERE pull_request_id = $1", prID).Scan(&status)
	if err == sql.ErrNoRows {
		return errors.New("NOT_FOUND")
	}
	if err != nil {
		return err
	}

	if status == models.PRStatusMerged {
		return errors.New("PR_MERGED")
	}

	// Проверяем, назначен ли старый пользователь
	var isAssigned bool
	err = tx.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM reviewers WHERE pull_request_id = $1 AND user_id = $2)
	`, prID, oldUserID).Scan(&isAssigned)
	if err != nil {
		return err
	}
	if !isAssigned {
		return errors.New("NOT_ASSIGNED")
	}

	// Удаляем старого ревьювера
	_, err = tx.Exec("DELETE FROM reviewers WHERE pull_request_id = $1 AND user_id = $2", prID, oldUserID)
	if err != nil {
		return err
	}

	// Добавляем нового ревьювера
	_, err = tx.Exec(`
		INSERT INTO reviewers (pull_request_id, user_id)
		VALUES ($1, $2)
	`, prID, newUserID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetUserReviews получает все PR'ы, где пользователь назначен ревьювером
func (r *PRRepository) GetUserReviews(userID string) ([]models.PullRequestShortDTO, error) {
	rows, err := r.db.Query(`
		SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		FROM pull_requests pr
		INNER JOIN reviewers rev ON pr.pull_request_id = rev.pull_request_id
		WHERE rev.user_id = $1
		ORDER BY pr.created_at DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequestShortDTO
	for rows.Next() {
		var pr models.PullRequestShortDTO
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

// SelectRandomReviewers выбирает до 2 случайных активных ревьюверов из кандидатов
// исключая автора и текущих ревьюверов
func SelectRandomReviewers(candidates []models.User, excludeIDs []string, maxCount int) []string {
	// Отфильтровываем исключенные ID'ы
	excludeMap := make(map[string]bool)
	for _, id := range excludeIDs {
		excludeMap[id] = true
	}

	var available []string
	for _, candidate := range candidates {
		if !excludeMap[candidate.UserID] {
			available = append(available, candidate.UserID)
		}
	}

	// Перемешиваем и выбираем до maxCount
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(available), func(i, j int) {
		available[i], available[j] = available[j], available[i]
	})

	count := maxCount
	if len(available) < count {
		count = len(available)
	}

	return available[:count]
}
