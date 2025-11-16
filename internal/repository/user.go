package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/MiRRoRise/pr-reviewer/internal/api"
)

// Ошибки репозитория
var (
	ErrUserNotFound = errors.New("user not found")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) SetUserActive(ctx context.Context, userId string, isActive bool) (api.User, error) {
	var user api.User

	err := r.db.QueryRowContext(ctx,
		"UPDATE users SET is_active = $2 WHERE user_id = $1 RETURNING user_id, username, team_name, is_active",
		userId, isActive,
	).Scan(&user.UserId, &user.Username, &user.TeamName, &user.IsActive)

	if err != nil {
		if err == sql.ErrNoRows {
			return api.User{}, ErrUserNotFound
		}
		return api.User{}, fmt.Errorf("update user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetUser(ctx context.Context, userId string) (api.User, error) {
	var user api.User

	err := r.db.QueryRowContext(ctx,
		`SELECT user_id, username, team_name, is_active
		FROM users
		WHERE user_id = $1`,
		userId,
	).Scan(&user.UserId, &user.Username, &user.TeamName, &user.IsActive)

	if err != nil {
		if err == sql.ErrNoRows {
			return api.User{}, ErrUserNotFound
		}
		return api.User{}, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetTeamReviewers(ctx context.Context, teamName string, authorId string, limit int) ([]api.User, error) {
	var users []api.User

	rows, err := r.db.QueryContext(ctx,
		`SELECT user_id, username, team_name, is_active
		FROM users
		WHERE is_active = TRUE AND team_name = $1 AND user_id != $2
		LIMIT $3`,
		teamName, authorId, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("get team reviewers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user api.User
		if err := rows.Scan(&user.UserId, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}
