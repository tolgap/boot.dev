package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/tolgap/blog/internal/database"
)

func middlewareLoggedIn(handler func(s *state, c command, user database.User) error) func(*state, command) error {
	return func(s *state, c command) error {
		if len(s.cfg.CurrentUserName) == 0 {
			return errors.New("not logged in, use: login <username>")
		}

		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("no login found, register first: %v", err)
		}

		return handler(s, c, user)
	}
}
