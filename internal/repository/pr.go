package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/MiRRoRise/pr-reviewer/internal/api"
	"github.com/lib/pq"
)

// Ошибки репозитория
var (
	ErrPrNotFound = errors.New("pull request not found")
	ErrPrExists   = errors.New("pull request already exists")
)

type PrRepository struct {
	db *sql.DB
}

func NewPrRepository(db *sql.DB) *PrRepository {
	return &PrRepository{db: db}
}

func (r *PrRepository) SetPrMerge(ctx context.Context, mergeId string) (api.PullRequest, error) {
	var pr api.PullRequest
	timeMerge := time.Now()

	err := r.db.QueryRowContext(ctx,
		`UPDATE prs 
		SET status = 'MERGED', merged_at = $1 
		WHERE pull_request_id = $2
		RETURNING pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at`,
		timeMerge, mergeId,
	).Scan(&pr.PullRequestId, &pr.PullRequestName, &pr.AuthorId, &pr.Status, pq.Array(&pr.AssignedReviewers), &pr.CreatedAt, &pr.MergedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return api.PullRequest{}, ErrPrNotFound
		}
		return api.PullRequest{}, fmt.Errorf("set pr merge: %w", err)
	}

	return pr, nil
}

func (r *PrRepository) CreatePr(ctx context.Context, pullRequestId, pullRequestName, authorId string, users []api.User) (api.PullRequest, error) {
	reviewers := make([]string, 0, len(users))
	for _, reviewer := range users {
		reviewers = append(reviewers, reviewer.UserId)
	}

	now := time.Now()

	var resPr api.PullRequest
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO prs (pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (pull_request_id) DO NOTHING
		 RETURNING pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at`,
		pullRequestId, pullRequestName, authorId, api.PullRequestStatusOPEN, pq.Array(reviewers), now,
	).Scan(
		&resPr.PullRequestId,
		&resPr.PullRequestName,
		&resPr.AuthorId,
		&resPr.Status,
		pq.Array(&resPr.AssignedReviewers),
		&resPr.CreatedAt,
		&resPr.MergedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// INSERT был проигнорирован из-за конфликта
			return api.PullRequest{}, ErrPrExists
		}
		return api.PullRequest{}, fmt.Errorf("create pr: %w", err)
	}

	return resPr, nil
}

func (r *PrRepository) GetUserPrs(ctx context.Context, userId string) ([]api.PullRequestShort, error) {
	var prs []api.PullRequestShort

	rows, err := r.db.QueryContext(ctx,
		`SELECT pull_request_id, pull_request_name, author_id, status
		FROM prs
		WHERE $1 = ANY(assigned_reviewers)`,
		userId,
	)
	if err != nil {
		return nil, fmt.Errorf("get user prs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pr api.PullRequestShort
		if err := rows.Scan(&pr.PullRequestId, &pr.PullRequestName, &pr.AuthorId, &pr.Status); err != nil {
			return nil, fmt.Errorf("scan pr: %w", err)
		}
		prs = append(prs, pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return prs, nil
}

func (r *PrRepository) GetPrByID(ctx context.Context, prId string) (api.PullRequest, error) {
	var pr api.PullRequest

	err := r.db.QueryRowContext(ctx,
		`SELECT pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at
		 FROM prs 
		 WHERE pull_request_id = $1`,
		prId,
	).Scan(
		&pr.PullRequestId,
		&pr.PullRequestName,
		&pr.AuthorId,
		&pr.Status,
		pq.Array(&pr.AssignedReviewers),
		&pr.CreatedAt,
		&pr.MergedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return api.PullRequest{}, ErrPrNotFound
		}
		return api.PullRequest{}, fmt.Errorf("get pr by id: %w", err)
	}

	return pr, nil
}

func (r *PrRepository) UpdatePRReviewers(ctx context.Context, prID string, reviewers []string) (api.PullRequest, error) {
	var pr api.PullRequest

	err := r.db.QueryRowContext(ctx,
		`UPDATE prs 
		 SET assigned_reviewers = $1 
		 WHERE pull_request_id = $2
		 RETURNING pull_request_id, pull_request_name, author_id, status, assigned_reviewers, created_at, merged_at`,
		pq.Array(reviewers), prID,
	).Scan(
		&pr.PullRequestId,
		&pr.PullRequestName,
		&pr.AuthorId,
		&pr.Status,
		pq.Array(&pr.AssignedReviewers),
		&pr.CreatedAt,
		&pr.MergedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return api.PullRequest{}, ErrPrNotFound
		}
		return api.PullRequest{}, fmt.Errorf("update pr reviewers: %w", err)
	}

	return pr, nil
}
