package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tolgap/blog/internal/database"
)

func unfollowHandler(s *state, c command, user database.User) error {
	if len(c.arguments) != 1 {
		return fmt.Errorf("unfollow command requires 1 argument: unfollow <feed-url>")
	}

	feedURL := c.arguments[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("could not find feed: %v", err)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error unfollowing feed: %v", err)
	}

	log.Printf("unfollowed feed %s", feed.Name)

	return nil
}
