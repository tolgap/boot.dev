package main

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/tolgap/boot.dev/peril/internal/gamelogic"
	"github.com/tolgap/boot.dev/peril/internal/pubsub"
	"github.com/tolgap/boot.dev/peril/internal/routing"
)

func main() {
	fmt.Println("Starting Peril server...")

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

	channel, err := conn.Channel()
	if err != nil {
		log.Fatalf("Error opening channel")
	}

	err = pubsub.SubscribeGob(
		conn,
		routing.ExchangePerilTopic,
		routing.GameLogSlug,
		routing.GameLogSlug+".*",
		pubsub.DurableQueueType,
		handleLog,
	)
	if err != nil {
		log.Fatalf("Error subscribing logs queue: %v", err)
	}

	err = pubsub.PublishJSON(channel, routing.ExchangePerilDirect, routing.PauseKey, routing.PlayingState{
		IsPaused: true,
	})

	gamelogic.PrintServerHelp()

gameloop:
	for {
		cmds := gamelogic.GetInput()
		if len(cmds) == 0 {
			continue
		}

		cmd := cmds[0]
		switch cmd {
		case "pause":
			fmt.Println("Sending pause message")
			err = pubsub.PublishJSON(channel, routing.ExchangePerilDirect, routing.PauseKey, routing.PlayingState{
				IsPaused: true,
			})
			if err != nil {
				log.Fatalf("error: %v", err)
			}

		case "resume":
			fmt.Println("Sending resume message")
			err = pubsub.PublishJSON(channel, routing.ExchangePerilDirect, routing.PauseKey, routing.PlayingState{
				IsPaused: false,
			})
			if err != nil {
				log.Fatalf("error: %v", err)
			}
		case "quit":
			fmt.Println("Exiting game")
			break gameloop
		default:
			fmt.Printf("Unknown command: %s\n", cmd)
		}
	}
}
