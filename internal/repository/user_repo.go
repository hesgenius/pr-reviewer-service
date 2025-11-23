package repository

import (
	"database/sql"
	"errors"
	"pr-reviewer-service/internal/models"
)

// UserRepository обрабатывает операции с пользователями в БД
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository создает новый репозиторий пользователей
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetUser получает пользователя по ID
func (r *UserRepository) GetUser(userID string) (*models.User, error) {
	var user models.User
	err := r.db.QueryRow(`
		SELECT user_id, username, team_name, is_active, created_at, updated_at
		FROM users
		WHERE user_id = $1
	`, userID).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, errors.New("NOT_FOUND")
	}
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// SetIsActive обновляет статус активности пользователя
func (r *UserRepository) SetIsActive(userID string, isActive bool) (*models.User, error) {
	// Обновляем пользователя
	result, err := r.db.Exec(`
		UPDATE users 
		SET is_active = $1, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $2
	`, isActive, userID)

	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.New("NOT_FOUND")
	}

	// Возвращаем обновленного пользователя
	return r.GetUser(userID)
}

// GetActiveTeamMembers получает всех активных участников команды, исключая конкретного пользователя
func (r *UserRepository) GetActiveTeamMembers(teamName string, excludeUserID string) ([]models.User, error) {
	rows, err := r.db.Query(`
		SELECT user_id, username, team_name, is_active, created_at, updated_at
		FROM users
		WHERE team_name = $1 AND is_active = true AND user_id != $2
		ORDER BY user_id
	`, teamName, excludeUserID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// UserExists проверяет наличие пользователя
func (r *UserRepository) UserExists(userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE user_id = $1)", userID).Scan(&exists)
	return exists, err
}
