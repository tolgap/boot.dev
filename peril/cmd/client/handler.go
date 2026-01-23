package main

import (
	"fmt"

	"github.com/tolgap/boot.dev/peril/internal/gamelogic"
	"github.com/tolgap/boot.dev/peril/internal/routing"
)

func handlerPause(gs *gamelogic.GameState) func(routing.PlayingState) {
	defer fmt.Print(">")

	return func(ps routing.PlayingState) {
		gs.HandlePause(ps)
	}
}
