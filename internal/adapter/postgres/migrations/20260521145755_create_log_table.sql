-- +goose Up
SELECT 'up SQL query';

CREATE TABLE "logs" (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),

	email text,
	password text,

	created_at timestamptz not null default now()
);

-- +goose Down
SELECT 'down SQL query';
