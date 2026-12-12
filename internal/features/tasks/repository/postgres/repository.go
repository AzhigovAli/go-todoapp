package tasks_postgres_repository

import (
	core_postgres_pool "github.com/AzhigovAli/go-todoapp/internal/core/repository/postgres/pool"
)

type TasksPostgresRepository struct {
	pool core_postgres_pool.Pool
}

func NewTasksRepository(pool core_postgres_pool.Pool) *TasksPostgresRepository {
	return &TasksPostgresRepository{
		pool: pool,
	}
}
