package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/tolgap/blog/internal/database"
)

const feedURL = "https://www.wagslane.dev/index.xml"

func aggHandler(s *state, c command) error {
	if len(c.arguments) != 1 {
		return fmt.Errorf("agg command takes 1 argument, usage: agg <duration>")
	}

	timeBetweenReqs, err := time.ParseDuration(c.arguments[0])
	if err != nil {
		return fmt.Errorf("error parsing argument: %v", err)
	}

	log.Printf("collecting feeds every %v", timeBetweenReqs)

	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return fmt.Errorf("error scraping feed: %v", err)
		}
	}
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	currentTime := time.Now().UTC()
	err = s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		ID:            feed.ID,
		LastFetchedAt: sql.NullTime{Time: currentTime},
		UpdatedAt:     currentTime,
	})
	if err != nil {
		return err
	}

	for _, rssItem := range rssFeed.Channel.Item {
		log.Println(rssItem.Title)
	}

	return nil
}
