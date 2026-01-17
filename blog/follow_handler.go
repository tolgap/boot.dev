package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/tolgap/blog/internal/database"
)

func followHandler(s *state, c command) error {
	if len(c.arguments) != 1 {
		return errors.New("follow expects 1 argument: follow <feed-url>")
	}

	user, err := s.getCurrentUser(context.Background())
	if err != nil {
		return err
	}

	feedURL := c.arguments[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), feedURL)
	if err != nil {
		return err
	}

	currentTime := time.Now().UTC()
	feedFollow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	})
	if err != nil {
		return err
	}

	log.Printf("%s (%s)", feedFollow.Feed.Name, feedFollow.User.Name)

	return nil
}
