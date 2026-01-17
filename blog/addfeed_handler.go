package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/tolgap/blog/internal/database"
)

func addfeedHandler(s *state, c command) error {
	if len(c.arguments) != 2 {
		return errors.New("incorrect arguments, usage: addfeed <name> <url>")
	}

	user, err := s.getCurrentUser(context.Background())
	if err != nil {
		return err
	}

	feedName := c.arguments[0]
	feedURL := c.arguments[1]
	currentTime := time.Now().UTC()

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		UserID:    user.ID,
		Name:      feedName,
		Url:       feedURL,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	})

	if err != nil {
		return err
	}

	log.Println(feed)

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	})
	if err != nil {
		return fmt.Errorf("could not follow created feed: %v", err)
	}

	return nil
}
