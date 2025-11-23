package repository

import (
	"database/sql"
	"errors"
	"pr-reviewer-service/internal/models"
)

// TeamRepository обрабатывает операции с командами в БД
type TeamRepository struct {
	db *sql.DB
}

// NewTeamRepository создает новый репозиторий команд
func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

// CreateTeam создает новую команду с участниками
// Возвращает ошибку, если команда уже существует
func (r *TeamRepository) CreateTeam(team models.TeamDTO) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Проверяем, существует ли команда
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", team.TeamName).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("TEAM_EXISTS")
	}

	// Вставляем команду
	_, err = tx.Exec("INSERT INTO teams (team_name) VALUES ($1)", team.TeamName)
	if err != nil {
		return err
	}

	// Вставляем или обновляем членов
	for _, member := range team.Members {
		_, err = tx.Exec(`
			INSERT INTO users (user_id, username, team_name, is_active)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id) 
			DO UPDATE SET username = $2, team_name = $3, is_active = $4, updated_at = CURRENT_TIMESTAMP
		`, member.UserID, member.Username, team.TeamName, member.IsActive)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetTeam получает команду со всеми ее участниками
func (r *TeamRepository) GetTeam(teamName string) (*models.TeamDTO, error) {
	// Проверяем наличие команды
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", teamName).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("NOT_FOUND")
	}

	// Получаем участников команды
	rows, err := r.db.Query(`
		SELECT user_id, username, is_active 
		FROM users 
		WHERE team_name = $1
		ORDER BY user_id
	`, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []models.TeamMemberDTO{}
	for rows.Next() {
		var member models.TeamMemberDTO
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return &models.TeamDTO{
		TeamName: teamName,
		Members:  members,
	}, nil
}

// TeamExists проверяет наличие команды
func (r *TeamRepository) TeamExists(teamName string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)", teamName).Scan(&exists)
	return exists, err
}
