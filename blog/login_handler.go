package main

import "fmt"

func loginHandler(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return fmt.Errorf("command %s was not provided arugments", cmd.name)
	}

	username := cmd.arguments[0]
	s.cfg.SetUser(username)

	return nil
}
