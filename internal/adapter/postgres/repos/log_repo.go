package repos

import "github.com/jackc/pgx/v5/pgxpool"

type LogRepo struct {
	pool *pgxpool.Pool
}

func NewLogRepo(pool *pgxpool.Pool) *LogRepo {
	return &LogRepo{
		pool: pool,
	}
}
