package main

import (
	"context"
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func main() {
	conn, err := amqp091.Dial("amqp://ibrohim:ibrohim@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	chn, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	defer chn.Close()

	ctx := context.Background()
	msgs, err := chn.ConsumeWithContext(
		ctx,
		"all_massages",
		"Bebas",
		true,
		false,
		false,
		false,
		nil,
	)
	failOnError(err, "Failed to publish a message")

	for msg := range msgs {
		fmt.Println("Routing Key : ", msg.RoutingKey)
		fmt.Println("Body : ", string(msg.Body))
	}
}
