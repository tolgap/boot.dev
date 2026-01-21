package main

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/tolgap/blog/internal/database"
)

func handlerBrowse(s *state, c command, user database.User) error {
	limit := int32(2)
	if len(c.arguments) == 1 {
		providedLimit, err := strconv.Atoi(c.arguments[0])
		if err != nil {
			return fmt.Errorf("error parsing limit: %v", err)
		}
		limit = int32(providedLimit)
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
