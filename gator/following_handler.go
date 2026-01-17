package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/tolgap/blog/internal/database"
)

func followingHandler(s *state, c command, user database.User) error {
	if len(c.arguments) != 0 {
		return errors.New("following command expects no arguments")
	}

	follows, err := s.db.GetFeedFollowsByUserId(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error fetching followed feeds: %v", err)
	}

	for _, follow := range follows {
		log.Printf("%s (%s)\n", follow.FeedName, follow.CreatorName)
	}

	return nil
}
