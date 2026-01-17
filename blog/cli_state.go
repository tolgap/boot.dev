package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/tolgap/blog/internal/config"
	"github.com/tolgap/blog/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func (s *state) getCurrentUser(ctx context.Context) (database.User, error) {
	if len(s.cfg.CurrentUserName) == 0 {
		return database.User{}, errors.New("not logged in, use: login <username>")
	}

	fmt.Println(s.cfg.CurrentUserName)

	user, err := s.db.GetUser(ctx, s.cfg.CurrentUserName)
	if err != nil {
		return database.User{}, fmt.Errorf("no login found, register first: %v", err)
	}

	return user, nil
}
