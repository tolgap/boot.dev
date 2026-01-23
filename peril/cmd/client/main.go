package main

import (
	"fmt"
	"log"
	"strings"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/tolgap/boot.dev/peril/internal/gamelogic"
	"github.com/tolgap/boot.dev/peril/internal/pubsub"
	"github.com/tolgap/boot.dev/peril/internal/routing"
)

func main() {
	fmt.Println("Starting Peril client...")

	amqpURL := "amqp://guest:guest@localhost:5672/"
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("error connecting to rabbitmq: %v", err)
	}

	fmt.Println("Connected to RabbitMQ")

	defer func() {
		fmt.Println("Closing RabbitMQ connection")
		conn.Close()
	}()

	username, err := gamelogic.ClientWelcome()
	if err != nil {
		log.Fatalf("Error reading username: %v", err)
	}

	state := gamelogic.NewGameState(username)

	userQueueName := strings.Join([]string{routing.PauseKey, username}, ".")
	err = pubsub.SubscribeJSON(
		conn,
		routing.ExchangePerilDirect,
		userQueueName,
		routing.PauseKey,
		pubsub.TransientQueueType,
		handlerPause(state),
	)
	if err != nil {
		log.Fatalf("Error subscribing to pause key: %v", err)
	}

gameloop:
	for {
		cmds := gamelogic.GetInput()
		if len(cmds) == 0 {
			continue
		}

		cmd := cmds[0]
		switch cmd {
		case "spawn":
			err := state.CommandSpawn(cmds)
			if err != nil {
				fmt.Printf("Error spawning units: %v\n", err)
			}
		case "move":
			_, err := state.CommandMove(cmds)
			if err != nil {
				fmt.Printf("Error moving units: %v\n", err)
			}
		case "status":
			state.CommandStatus()
		case "help":
			gamelogic.PrintClientHelp()
		case "spam":
			fmt.Println("Spamming not allowed yet!")
		case "quit":
			break gameloop
		default:
			fmt.Printf("Unknown command: %s\n", cmd)
		}
	}
}
