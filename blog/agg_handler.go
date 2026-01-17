package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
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

	log.Printf("fetching feed: %s", feed.Url)

	for _, rssItem := range rssFeed.Channel.Item {
		if rssItem.Title == "" {
			log.Printf("item has empty title, skipping: %s\n", rssItem.Link)
			continue
		}

		post, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			FeedID:      feed.ID,
			Title:       rssItem.Title,
			Description: sql.NullString{String: rssItem.Description, Valid: true},
			Url:         rssItem.Link,
			PublishedAt: parsePublishedAt(rssItem.PubDate),
			CreatedAt:   currentTime,
		})

		if err != nil && strings.Contains(err.Error(), "duplicate key value") {
			continue
		}

		if err != nil {
			log.Printf("error saving post: %v\n", err)
		}

		log.Printf("created post: %s\n", post.Title)
	}

	return nil
}

func parsePublishedAt(raw string) sql.NullTime {
	publishedAt, err := time.Parse(time.RFC1123Z, raw)
	if err != nil {
		return sql.NullTime{}
	}

	return sql.NullTime{
		Time:  publishedAt,
		Valid: true,
	}
}
