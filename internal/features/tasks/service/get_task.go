package tasks_service

import (
	"context"
	"fmt"

	"github.com/AzhigovAli/go-todoapp/internal/core/domain"
)

func (s *TasksService) GetTask(ctx context.Context, taskID int) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, taskID)
	if err != nil {
		return domain.Task{}, fmt.Errorf("failed to get task by id: %w", err)
	}

	return task, nil
}
