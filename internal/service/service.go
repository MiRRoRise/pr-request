package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/MiRRoRise/pr-reviewer/internal/api"
	"github.com/MiRRoRise/pr-reviewer/internal/repository"
)

// Ошибки бизнес-логики
var (
	ErrInvalidTeamName = errors.New("team name cannot be empty")
	ErrNoMembers       = errors.New("team must have at least one member")
	ErrInvalidMember   = errors.New("member must have user_id and username")
	ErrInvalidUserId   = errors.New("user_id cannot be empty")
	ErrInvalidMergeId  = errors.New("mergeId cannot be empty")
	ErrInvalidPRId     = errors.New("invalid pull request id")
	ErrInvalidPRName   = errors.New("invalid pull request name")
	ErrAuthorNotFound  = errors.New("author not found")
	ErrPRMerged        = errors.New("cannot reassign on merged PR")
	ErrNotAssigned     = errors.New("reviewer is not assigned to this PR")
	ErrNoCandidate     = errors.New("no active replacement candidate in team")
)

type Service struct {
	teamRepo *repository.TeamRepository
	userRepo *repository.UserRepository
	prRepo   *repository.PrRepository
}

func NewService(teamRepo *repository.TeamRepository, userRepo *repository.UserRepository, prRepo *repository.PrRepository) *Service {
	return &Service{
		teamRepo: teamRepo,
		userRepo: userRepo,
		prRepo:   prRepo,
	}
}

func (s *Service) CreateTeam(ctx context.Context, team api.Team) (api.Team, error) {
	if err := s.validateTeam(team); err != nil {
		return api.Team{}, err
	}

	if err := s.teamRepo.CreateTeam(ctx, team); err != nil {
		return api.Team{}, err
	}

	return team, nil
}

// Проверяем бизнес-правила
func (s *Service) validateTeam(team api.Team) error {
	if strings.TrimSpace(team.TeamName) == "" {
		return ErrInvalidTeamName
	}

	if len(team.Members) == 0 {
		return ErrNoMembers
	}

	for i, member := range team.Members {
		if strings.TrimSpace(member.UserId) == "" || strings.TrimSpace(member.Username) == "" {
			return fmt.Errorf("%w: member at index %d", ErrInvalidMember, i)
		}
	}

	return nil
}

func (s *Service) GetTeam(ctx context.Context, teamName string) (api.Team, error) {
	if strings.TrimSpace(teamName) == "" {
		return api.Team{}, ErrInvalidTeamName
	}

	team, err := s.teamRepo.GetTeam(ctx, teamName)
	if err != nil {
		return api.Team{}, err
	}

	return team, nil
}

func (s *Service) SetUserActive(ctx context.Context, userId string, isActive bool) (api.User, error) {
	if strings.TrimSpace(userId) == "" {
		return api.User{}, ErrInvalidUserId
	}

	user, err := s.userRepo.SetUserActive(ctx, userId, isActive)
	if err != nil {
		return api.User{}, err
	}

	return user, nil
}

func (s *Service) SetPrMerge(ctx context.Context, mergeId string) (api.PullRequest, error) {
	if strings.TrimSpace(mergeId) == "" {
		return api.PullRequest{}, ErrInvalidMergeId
	}

	pr, err := s.prRepo.SetPrMerge(ctx, mergeId)
	if err != nil {
		return api.PullRequest{}, err
	}

	return pr, nil
}

func (s *Service) CreatePr(ctx context.Context, pullRequestId, pullRequestName, authorId string) (api.PullRequest, error) {
	if strings.TrimSpace(pullRequestId) == "" {
		return api.PullRequest{}, ErrInvalidPRId
	}

	if strings.TrimSpace(pullRequestName) == "" {
		return api.PullRequest{}, ErrInvalidPRName
	}

	if strings.TrimSpace(authorId) == "" {
		return api.PullRequest{}, ErrInvalidUserId
	}

	author, err := s.userRepo.GetUser(ctx, authorId)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return api.PullRequest{}, ErrAuthorNotFound
		}
		return api.PullRequest{}, err
	}

	reviewers, err := s.userRepo.GetTeamReviewers(ctx, author.TeamName, authorId, 2)
	if err != nil {
		return api.PullRequest{}, err
	}

	pr, err := s.prRepo.CreatePr(ctx, pullRequestId, pullRequestName, authorId, reviewers)
	if err != nil {
		return api.PullRequest{}, err
	}

	return pr, nil
}

func (s *Service) GetUserPrs(ctx context.Context, userId string) ([]api.PullRequestShort, error) {
	if strings.TrimSpace(userId) == "" {
		return nil, ErrInvalidUserId
	}

	prs, err := s.prRepo.GetUserPrs(ctx, userId)
	if err != nil {
		return nil, err
	}

	return prs, nil
}

func (s *Service) ReassignReviewer(ctx context.Context, prId, oldUserId string) (api.PullRequest, string, error) {
	if strings.TrimSpace(prId) == "" {
		return api.PullRequest{}, "", ErrInvalidPRId
	}
	if strings.TrimSpace(oldUserId) == "" {
		return api.PullRequest{}, "", ErrInvalidUserId
	}

	pr, err := s.prRepo.GetPrByID(ctx, prId)
	if err != nil {
		return api.PullRequest{}, "", err
	}

	if pr.Status == api.PullRequestStatusMERGED {
		return api.PullRequest{}, "", ErrPRMerged
	}

	oldReviewer, err := s.userRepo.GetUser(ctx, oldUserId)
	if err != nil {
		return api.PullRequest{}, "", repository.ErrUserNotFound
	}

	if !contains(pr.AssignedReviewers, oldUserId) {
		return api.PullRequest{}, "", ErrNotAssigned
	}

	replacement, err := s.findReplacementReviewer(ctx, oldReviewer.TeamName, oldUserId, pr.AuthorId, pr.AssignedReviewers)
	if err != nil {
		return api.PullRequest{}, "", err
	}

	newReviewers := make([]string, len(pr.AssignedReviewers))
	copy(newReviewers, pr.AssignedReviewers)
	for i, reviewer := range newReviewers {
		if reviewer == oldUserId {
			newReviewers[i] = replacement.UserId
			break
		}
	}

	updatedPR, err := s.prRepo.UpdatePRReviewers(ctx, prId, newReviewers)
	if err != nil {
		return api.PullRequest{}, "", err
	}

	return updatedPR, replacement.UserId, nil
}

// Вспомогательные методы
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (s *Service) findReplacementReviewer(ctx context.Context, teamName, excludeUserId, authorId string, existingReviewers []string) (api.User, error) {
	// Ищем активных пользователей команды, исключая:
	// - исключаемого пользователя
	// - автора PR
	// - уже назначенных ревьюверов
	candidates, err := s.userRepo.GetTeamReviewers(ctx, teamName, excludeUserId, 20) // берем больше кандидатов
	if err != nil {
		return api.User{}, err
	}

	var availableCandidates []api.User
	for _, candidate := range candidates {
		if candidate.UserId != authorId && !contains(existingReviewers, candidate.UserId) {
			availableCandidates = append(availableCandidates, candidate)
		}
	}

	if len(availableCandidates) == 0 {
		return api.User{}, ErrNoCandidate
	}

	// Берем первого подходящего кандидата
	return availableCandidates[0], nil
}
