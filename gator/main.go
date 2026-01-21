package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/tolgap/blog/internal/config"
	"github.com/tolgap/blog/internal/database"
)

func main() {
	cfg := config.Read()
	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatalf("error connecting to DB: %v", err)
	}

	dbQueries := database.New(db)

	s := &state{
		cfg: cfg,
		db:  dbQueries,
	}

	commands := &commands{
		handlers: map[string](func(s *state, c command) error){},
	}

	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("feeds", handlerFeeds)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		log.Fatalf("not enough arguments provided, need 2")
	}

	commandName := os.Args[1]
	commandArgs := os.Args[2:len(os.Args)]

	err = commands.run(s, command{
		name:      commandName,
		arguments: commandArgs,
	})

	if err != nil {
		log.Fatalf("error running command: %v", err)
	}
}
