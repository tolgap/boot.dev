package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerUsers(s *state, c command) error {
	if len(c.arguments) != 0 {
		return errors.New("command accepts no arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error fetching users from DB: %v", err)
	}

	for _, user := range users {
		fmt.Printf("* %s", user.Name)
		if user.Name == s.cfg.CurrentUserName {
			fmt.Print(" (current)")
		}
		fmt.Print("\n")
	}

	return nil
}
