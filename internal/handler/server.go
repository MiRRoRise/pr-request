package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MiRRoRise/pr-reviewer/internal/api"
	"github.com/MiRRoRise/pr-reviewer/internal/repository"
	"github.com/MiRRoRise/pr-reviewer/internal/service"
)

type Server struct {
	service *service.Service
}

func NewServer(db *sql.DB) *Server {
	teamRepo := repository.NewTeamRepository(db)
	userRepo := repository.NewUserRepository(db)
	prRepo := repository.NewPrRepository(db)

	return &Server{
		service: service.NewService(teamRepo, userRepo, prRepo),
	}
}

var _ api.ServerInterface = (*Server)(nil)

func (s *Server) PostTeamAdd(w http.ResponseWriter, r *http.Request) {
	var team api.Team

	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, "invalid json")
		return
	}

	createTeam, err := s.service.CreateTeam(r.Context(), team)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTeamExists):
			s.writeError(w, http.StatusBadRequest, api.TEAMEXISTS, "team_name already exists")
		case errors.Is(err, service.ErrInvalidTeamName),
			errors.Is(err, service.ErrNoMembers),
			errors.Is(err, service.ErrInvalidMember):
			// Ошибки валидации
			s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, err.Error())
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"team": createTeam,
	})
}

func (s *Server) GetTeamGet(w http.ResponseWriter, r *http.Request, params api.GetTeamGetParams) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "authorization required")
		return
	}

	if authHeader != "Bearer admin-token" && authHeader != "Bearer user-token" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "invalid token")
		return
	}

	getTeam, err := s.service.GetTeam(r.Context(), params.TeamName)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTeamNotFound):
			s.writeError(w, http.StatusNotFound, api.NOTFOUND, "team not found")
		case errors.Is(err, service.ErrInvalidTeamName):
			s.writeError(w, http.StatusBadRequest, api.NOTFOUND, "team name cannot be empty")
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusOK, getTeam)
}

func (s *Server) PostUsersSetIsActive(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer admin-token" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "missing or invalid admin token")
		return
	}

	var request api.PostUsersSetIsActiveJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, "invalid json")
		return
	}

	user, err := s.service.SetUserActive(r.Context(), request.UserId, request.IsActive)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			s.writeError(w, http.StatusNotFound, api.NOTFOUND, "user not found")
		case errors.Is(err, service.ErrInvalidUserId):
			s.writeError(w, http.StatusBadRequest, api.NOTFOUND, err.Error())
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"user": user,
	})
}

func (s *Server) PostPullRequestMerge(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer admin-token" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "admin token required")
		return
	}

	var request api.PostPullRequestMergeJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, "invalid json")
		return
	}

	pr, err := s.service.SetPrMerge(r.Context(), request.PullRequestId)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrPrNotFound):
			s.writeError(w, http.StatusNotFound, api.NOTFOUND, err.Error())
		case errors.Is(err, service.ErrInvalidMergeId):
			s.writeError(w, http.StatusBadRequest, api.NOTFOUND, err.Error())
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr": pr,
	})
}

func (s *Server) PostPullRequestCreate(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer admin-token" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "missing or invalid admin token")
		return
	}

	var request api.PostPullRequestCreateJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, "invalid json")
		return
	}

	pr, err := s.service.CreatePr(r.Context(), request.PullRequestId, request.PullRequestName, request.AuthorId)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrPrExists):
			s.writeError(w, http.StatusConflict, api.PREXISTS, "PR already exists")
		case errors.Is(err, service.ErrAuthorNotFound):
			s.writeError(w, http.StatusNotFound, api.NOTFOUND, "author not found")
		case errors.Is(err, service.ErrInvalidPRId),
			errors.Is(err, service.ErrInvalidPRName),
			errors.Is(err, service.ErrInvalidUserId):
			s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, err.Error())
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusCreated, map[string]interface{}{
		"pr": pr,
	})
}

func (s *Server) GetUsersGetReview(w http.ResponseWriter, r *http.Request, params api.GetUsersGetReviewParams) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "authorization required")
		return
	}

	if authHeader != "Bearer admin-token" && authHeader != "Bearer user-token" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "invalid token")
		return
	}

	userId := params.UserId
	prs, err := s.service.GetUserPrs(r.Context(), userId)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUserId):
			s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, "invalid user_id")
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userId,
		"pull_requests": prs,
	})
}

func (s *Server) PostPullRequestReassign(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer admin-token" {
		s.writeError(w, http.StatusUnauthorized, api.NOTFOUND, "admin token required")
		return
	}

	var request api.PostPullRequestReassignJSONBody
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, "invalid json")
		return
	}

	pr, replacedBy, err := s.service.ReassignReviewer(r.Context(), request.PullRequestId, request.OldUserId)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrPrNotFound):
			s.writeError(w, http.StatusNotFound, api.NOTFOUND, "pull request not found")
		case errors.Is(err, repository.ErrUserNotFound):
			s.writeError(w, http.StatusNotFound, api.NOTFOUND, "user not found")
		case errors.Is(err, service.ErrPRMerged):
			s.writeError(w, http.StatusConflict, api.PRMERGED, "cannot reassign on merged PR")
		case errors.Is(err, service.ErrNotAssigned):
			s.writeError(w, http.StatusConflict, api.NOTASSIGNED, "reviewer is not assigned to this PR")
		case errors.Is(err, service.ErrNoCandidate):
			s.writeError(w, http.StatusConflict, api.NOCANDIDATE, "no active replacement candidate in team")
		case errors.Is(err, service.ErrInvalidPRId),
			errors.Is(err, service.ErrInvalidUserId):
			s.writeError(w, http.StatusUnprocessableEntity, api.NOTFOUND, err.Error())
		default:
			s.writeError(w, http.StatusInternalServerError, api.NOTFOUND, "internal server error")
		}
		return
	}

	s.writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr":          pr,
		"replaced_by": replacedBy,
	})
}

// Вспомогательные методы
func (s *Server) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (s *Server) writeError(w http.ResponseWriter, status int, code api.ErrorResponseErrorCode, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(api.ErrorResponse{
		Error: struct {
			Code    api.ErrorResponseErrorCode `json:"code"`
			Message string                     `json:"message"`
		}{
			Code:    code,
			Message: message,
		},
	})
}
