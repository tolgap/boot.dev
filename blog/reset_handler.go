package main

import (
	"context"
	"fmt"
)

func resetHandler(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("could not empty users: %v", err)
	}

	fmt.Println("successfully reset users")

	return nil
}
