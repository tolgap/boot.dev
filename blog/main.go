package main

import (
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/tolgap/blog/internal/config"
)

func main() {
	cfg := config.Read()
	s := &state{
		cfg: cfg,
	}

	commands := &commands{
		handlers: map[string](func(s *state, c command) error){},
	}

	commands.register("login", loginHandler)

	if len(os.Args) < 2 {
		log.Fatalf("not enough arguments provided, need 2")
	}

	commandName := os.Args[1]
	commandArgs := os.Args[2:len(os.Args)]

	err := commands.run(s, command{
		name:      commandName,
		arguments: commandArgs,
	})

	if err != nil {
		log.Fatalf("error running command: %v", err)
	}
}
