package handlers

import (
	"encoding/json"
	"net/http"
	"pr-reviewer-service/internal/models"
	"pr-reviewer-service/internal/repository"
)

// UserHandler - структура для обработки запросов, связанных с пользователями
type UserHandler struct {
	userRepo *repository.UserRepository
	prRepo   *repository.PRRepository
}

// NewUserHandler создает новый обработчик пользователей
func NewUserHandler(userRepo *repository.UserRepository, prRepo *repository.PRRepository) *UserHandler {
	return &UserHandler{
		userRepo: userRepo,
		prRepo:   prRepo,
	}
}

// POST /users/setIsActive
func (h *UserHandler) SetIsActive(w http.ResponseWriter, r *http.Request) {
	var req models.SetIsActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "invalid request body")
		return
	}

	if req.UserID == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "user_id is required")
		return
	}

	user, err := h.userRepo.SetIsActive(req.UserID, req.IsActive)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "user not found")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	RespondJSON(w, http.StatusOK, models.UserResponse{
		User: models.UserDTO{
			UserID:   user.UserID,
			Username: user.Username,
			TeamName: user.TeamName,
			IsActive: user.IsActive,
		},
	})
}

// GET /users/getReview
func (h *UserHandler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "user_id is required")
		return
	}

	prs, err := h.prRepo.GetUserReviews(userID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Возвращаем пустой массив, если PR'ов не найдено
	if prs == nil {
		prs = []models.PullRequestShortDTO{}
	}

	RespondJSON(w, http.StatusOK, models.UserReviewsResponse{
		UserID:       userID,
		PullRequests: prs,
	})
}
