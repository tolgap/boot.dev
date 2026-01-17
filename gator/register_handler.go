package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/tolgap/blog/internal/database"
)

func registerHandler(s *state, c command) error {
	if len(c.arguments) != 1 {
		return errors.New("usage: register <username>")
	}

	name := c.arguments[0]
	userUUID := uuid.New()
	currentTime := time.Now().UTC()

	_, err := s.db.GetUser(context.Background(), name)
	if err == nil {
		return errors.New("user already exists")
	}

	createdUser, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        userUUID,
		Name:      name,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	})

	if err != nil {
		return fmt.Errorf("error creating user: %v", err)
	}

	log.Printf("user in database: %v", createdUser)

	s.cfg.SetUser(name)

	return nil
}
