package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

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

	channel, err := conn.Channel()
	if err != nil {
		log.Fatalf("Error opening channel: %v", err)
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

	armyQueueName := strings.Join([]string{routing.ArmyMovesPrefix, username}, ".")
	err = pubsub.SubscribeJSON(
		conn,
		routing.ExchangePerilTopic,
		armyQueueName,
		routing.ArmyMovesPrefix+".*",
		pubsub.TransientQueueType,
		handlerMove(state, channel),
	)
	if err != nil {
		log.Fatalf("Error subscribing to move key: %v", err)
	}

	err = pubsub.SubscribeJSON(
		conn,
		routing.ExchangePerilTopic,
		routing.WarRecognitionsPrefix,
		routing.WarRecognitionsPrefix+".*",
		pubsub.DurableQueueType,
		handlerWar(state, channel),
	)
	if err != nil {
		log.Fatalf("Error subscribing to war key: %v", err)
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
			move, err := state.CommandMove(cmds)
			if err != nil {
				fmt.Printf("Error moving units: %v\n", err)
			}

			err = pubsub.PublishJSON(channel, routing.ExchangePerilTopic, armyQueueName, move)
			if err != nil {
				fmt.Printf("Error publishing move: %v\n", err)
			}
			fmt.Printf("Published move for %s: %v to %s\n", move.Player.Username, move.Units, move.ToLocation)
		case "status":
			state.CommandStatus()
		case "help":
			gamelogic.PrintClientHelp()
		case "spam":
			if len(cmds) != 2 {
				fmt.Printf("Provide an argument to the spam command")
				continue
			}
			num, err := strconv.Atoi(cmds[1])
			if err != nil {
				fmt.Printf("spam command requires a number: %s", cmds[1])
			}

			for range num {
				msg := gamelogic.GetMaliciousLog()
				sendLog(channel, routing.GameLog{
					CurrentTime: time.Now(),
					Message:     msg,
					Username:    username,
				})
			}
		case "quit":
			break gameloop
		default:
			fmt.Printf("Unknown command: %s\n", cmd)
		}
	}
}
