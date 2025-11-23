package handlers

import (
	"encoding/json"
	"net/http"
	"pr-reviewer-service/internal/models"
	"pr-reviewer-service/internal/repository"
)

// TeamHandler обрабатывает запросы, связанные с командами
type TeamHandler struct {
	teamRepo *repository.TeamRepository
}

// NewTeamHandler создает новый обработчик команд
func NewTeamHandler(teamRepo *repository.TeamRepository) *TeamHandler {
	return &TeamHandler{teamRepo: teamRepo}
}

// POST /team/add
func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	var team models.TeamDTO
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "invalid request body")
		return
	}

	// Валидируем входные данные
	if team.TeamName == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "team_name is required")
		return
	}
	if len(team.Members) == 0 {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "at least one member is required")
		return
	}

	err := h.teamRepo.CreateTeam(team)
	if err != nil {
		if err.Error() == "TEAM_EXISTS" {
			RespondError(w, http.StatusBadRequest, models.ErrorCodeTeamExists, "team_name already exists")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Возвращаем созданную команду
	createdTeam, err := h.teamRepo.GetTeam(team.TeamName)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	RespondJSON(w, http.StatusCreated, models.TeamResponse{Team: *createdTeam})
}

// GET /team/get
func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "team_name is required")
		return
	}

	team, err := h.teamRepo.GetTeam(teamName)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "team not found")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	RespondJSON(w, http.StatusOK, team)
}
