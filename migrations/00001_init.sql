-- +goose Up
CREATE TABLE IF NOT EXISTS teams (
    name TEXT PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS users (
    user_id TEXT PRIMARY KEY,  
    username TEXT NOT NULL,
    team_name TEXT NOT NULL REFERENCES teams(name) ON DELETE CASCADE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE  
);

CREATE TABLE IF NOT EXISTS prs (
    pull_request_id TEXT PRIMARY KEY,
    pull_request_name TEXT NOT NULL,
    author_id TEXT NOT NULL REFERENCES users(user_id), 
    status TEXT NOT NULL CHECK (status IN ('OPEN', 'MERGED')) DEFAULT 'OPEN',
    assigned_reviewers TEXT[] DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),  
    merged_at TIMESTAMPTZ  
);

CREATE INDEX IF NOT EXISTS idx_users_team_active ON users(team_name, is_active);
CREATE INDEX IF NOT EXISTS idx_pr_reviewers ON prs USING GIN(assigned_reviewers);

-- +goose Down
DROP TABLE IF EXISTS prs;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS teams;