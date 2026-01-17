package main

import (
	"context"
	"errors"
	"log"
)

func feedsHandler(s *state, c command) error {
	if len(c.arguments) != 0 {
		return errors.New("feeds command accepts no arguments")
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		log.Printf("%s (%s): %s", feed.Name, feed.User.Name, feed.Url)
	}

	return nil
}
