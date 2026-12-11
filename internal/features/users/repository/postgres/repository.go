package users_postgres_repository

import (
	core_postgres_pool "github.com/AzhigovAli/go-todoapp/internal/core/repository/postgres/pool"
)

type UsersPostgresRepository struct {
	pool core_postgres_pool.Pool
}

func NewUsersRepository(pool core_postgres_pool.Pool) *UsersPostgresRepository {
	return &UsersPostgresRepository{
		pool: pool,
	}
}
