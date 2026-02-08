package main

import (
	"context"
	"log"
	"time"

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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	msg := amqp091.Publishing{
		Headers: amqp091.Table{
			"sample": "value",
			"type":   "report",
			"format": "pdf",
		},
		Body: []byte("ini adalah pesan dari golang ke exchange topic"),
	}

	err = chn.PublishWithContext(ctx, "events", "costumers.events.new", false, false, msg)
	failOnError(err, "Failed to send")
	log.Printf(" [x] Sent %s\n", msg)
}
