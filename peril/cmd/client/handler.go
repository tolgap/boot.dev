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

func handlerMove(gs *gamelogic.GameState) func(move gamelogic.ArmyMove) {
	defer fmt.Print(">")

	return func(mv gamelogic.ArmyMove) {
		gs.HandleMove(mv)
	}
}
