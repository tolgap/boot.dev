package main

import (
	"fmt"

	"github.com/tolgap/boot.dev/peril/internal/gamelogic"
	"github.com/tolgap/boot.dev/peril/internal/pubsub"
	"github.com/tolgap/boot.dev/peril/internal/routing"
)

func handleLog(gl routing.GameLog) pubsub.Acktype {
	defer fmt.Print(">")
	err := gamelogic.WriteLog(gl)
	if err != nil {
		return pubsub.NackRequeue
	}
	return pubsub.Ack
}
