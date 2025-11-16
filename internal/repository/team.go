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
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("team not found")
)

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) CreateTeam(ctx context.Context, team api.Team) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"INSERT INTO teams (name) VALUES ($1) ON CONFLICT (name) DO NOTHING",
		team.TeamName,
	)
	if err != nil {
		return fmt.Errorf("insert team: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrTeamExists
	}

	for _, member := range team.Members {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO users (user_id, username, team_name, is_active) 
             VALUES ($1, $2, $3, $4)
             ON CONFLICT (user_id) DO UPDATE SET
                username = EXCLUDED.username,
                team_name = EXCLUDED.team_name,
                is_active = EXCLUDED.is_active`,
			member.UserId, member.Username, team.TeamName, member.IsActive,
		)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", member.UserId, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *TeamRepository) GetTeam(ctx context.Context, teamName string) (api.Team, error) {
	var team api.Team

	err := r.db.QueryRowContext(ctx,
		"SELECT name FROM teams WHERE name = $1",
		teamName,
	).Scan(&team.TeamName)

	if err != nil {
		if err == sql.ErrNoRows {
			return api.Team{}, ErrTeamNotFound
		}
		return api.Team{}, fmt.Errorf("get team: %w", err)
	}

	rows, err := r.db.QueryContext(ctx,
		"SELECT user_id, username, is_active FROM users WHERE team_name = $1",
		teamName,
	)
	if err != nil {
		return api.Team{}, fmt.Errorf("get team members: %w", err)
	}
	defer rows.Close()

	team.Members = []api.TeamMember{}
	for rows.Next() {
		var member api.TeamMember
		if err := rows.Scan(&member.UserId, &member.Username, &member.IsActive); err != nil {
			return api.Team{}, fmt.Errorf("scan member: %w", err)
		}
		team.Members = append(team.Members, member)
	}

	if err := rows.Err(); err != nil {
		return api.Team{}, fmt.Errorf("rows error: %w", err)
	}

	return team, nil
}
