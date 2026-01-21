package main

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/tolgap/blog/internal/database"
)

func handlerBrowse(s *state, c command, user database.User) error {
	limit, err := getLimit(c)
	if err != nil {
		return err
	}

	posts, err := s.db.GetPostsByUserId(context.Background(), database.GetPostsByUserIdParams{
		UserID: user.ID,
		Limit:  limit,
	})

	if err != nil {
		return fmt.Errorf("error browsing posts: %v", err)
	}

	for _, post := range posts {
		log.Println(post)
	}

	return nil
}

func getLimit(c command) (int32, error) {
	limit := int32(2)
	if len(c.arguments) > 0 {
		providedLimit, err := strconv.Atoi(c.arguments[0])
		if err != nil {
			return 0, fmt.Errorf("error parsing limit: %v\n", err)
		}

		limit = int32(providedLimit)
	}

	return limit, nil
}
