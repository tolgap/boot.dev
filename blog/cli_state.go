package main

import (
	"github.com/tolgap/blog/internal/config"
	"github.com/tolgap/blog/internal/database"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}
