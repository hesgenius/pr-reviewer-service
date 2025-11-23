package handlers

import (
	"encoding/json"
	"net/http"
	"pr-reviewer-service/internal/models"
	"pr-reviewer-service/internal/repository"
)

// PRHandler обрабатывает запросы, связанные с pull request'ами
type PRHandler struct {
	prRepo   *repository.PRRepository
	userRepo *repository.UserRepository
}

// NewPRHandler создает новый обработчик PR
func NewPRHandler(prRepo *repository.PRRepository, userRepo *repository.UserRepository) *PRHandler {
	return &PRHandler{
		prRepo:   prRepo,
		userRepo: userRepo,
	}
}

// CreatePR обрабатывает POST /pullRequest/create
func (h *PRHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "invalid request body")
		return
	}

	// Валидируем входные данные
	if req.PullRequestID == "" || req.PullRequestName == "" || req.AuthorID == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "all fields are required")
		return
	}

	// Получаем автора для поиска его команды
	author, err := h.userRepo.GetUser(req.AuthorID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "author not found")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Получаем активных членов команды, исключая автора
	candidates, err := h.userRepo.GetActiveTeamMembers(author.TeamName, req.AuthorID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Выбираем до 2 ревьюверов
	reviewers := repository.SelectRandomReviewers(candidates, []string{req.AuthorID}, 2)

	// Создаем PR с назначенными ревьюверами
	pr, err := h.prRepo.CreatePR(req, reviewers)
	if err != nil {
		if err.Error() == "PR_EXISTS" {
			RespondError(w, http.StatusConflict, models.ErrorCodePRExists, "PR id already exists")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	RespondJSON(w, http.StatusCreated, models.PRResponse{PR: *pr})
}

// POST /pullRequest/merge
func (h *PRHandler) MergePR(w http.ResponseWriter, r *http.Request) {
	var req models.MergePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "invalid request body")
		return
	}

	if req.PullRequestID == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "pull_request_id is required")
		return
	}

	pr, err := h.prRepo.MergePR(req.PullRequestID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "pull request not found")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	RespondJSON(w, http.StatusOK, models.PRResponse{PR: *pr})
}

// POST /pullRequest/reassign
func (h *PRHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req models.ReassignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "invalid request body")
		return
	}

	if req.PullRequestID == "" || req.OldUserID == "" {
		RespondError(w, http.StatusBadRequest, models.ErrorCodeNotFound, "all fields are required")
		return
	}

	// Получаем PR для поиска автора
	pr, err := h.prRepo.GetPR(req.PullRequestID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "pull request not found")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Проверяем, не слит ли PR
	if pr.Status == models.PRStatusMerged {
		RespondError(w, http.StatusConflict, models.ErrorCodePRMerged, "cannot reassign on merged PR")
		return
	}

	// Получаем старого ревьювера для поиска его команды
	oldReviewer, err := h.userRepo.GetUser(req.OldUserID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "reviewer not found")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Получаем активных членов команды старого ревьювера
	// Исключаем автора и текущих ревьюверов
	excludeIDs := append(pr.AssignedReviewers, pr.AuthorID)
	candidates, err := h.userRepo.GetActiveTeamMembers(oldReviewer.TeamName, "")
	if err != nil {
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Выбираем нового ревьювера
	newReviewers := repository.SelectRandomReviewers(candidates, excludeIDs, 1)
	if len(newReviewers) == 0 {
		RespondError(w, http.StatusConflict, models.ErrorCodeNoCandidate, "no active replacement candidate in team")
		return
	}

	newReviewerID := newReviewers[0]

	// Выполняем переназначение
	err = h.prRepo.ReassignReviewer(req.PullRequestID, req.OldUserID, newReviewerID)
	if err != nil {
		if err.Error() == "NOT_FOUND" {
			RespondError(w, http.StatusNotFound, models.ErrorCodeNotFound, "pull request not found")
			return
		}
		if err.Error() == "PR_MERGED" {
			RespondError(w, http.StatusConflict, models.ErrorCodePRMerged, "cannot reassign on merged PR")
			return
		}
		if err.Error() == "NOT_ASSIGNED" {
			RespondError(w, http.StatusConflict, models.ErrorCodeNotAssigned, "reviewer is not assigned to this PR")
			return
		}
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	// Получаем обновленный PR
	updatedPR, err := h.prRepo.GetPR(req.PullRequestID)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, models.ErrorCodeNotFound, "internal server error")
		return
	}

	RespondJSON(w, http.StatusOK, models.ReassignResponse{
		PR:         *updatedPR,
		ReplacedBy: newReviewerID,
	})
}
