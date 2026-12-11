package users_service

import (
	"context"
	"fmt"

	"github.com/AzhigovAli/go-todoapp/internal/core/domain"
	core_errors "github.com/AzhigovAli/go-todoapp/internal/core/errors"
)

func (s *UsersService) GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error) {
	if limit != nil && *limit <= 0 {
		return nil, fmt.Errorf("limit must be non-negative: %w", core_errors.ErrInvalidArguments)
	}

	if offset != nil && *offset < 0 {
		return nil, fmt.Errorf("offset must be non-negative: %w", core_errors.ErrInvalidArguments)
	}

	users, err := s.usersRepository.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	return users, nil
}
