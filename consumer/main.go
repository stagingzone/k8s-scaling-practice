package main

import (
	"log"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	// Ambil config dari environment variable
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}
	podName := os.Getenv("POD_NAME")
	if podName == "" {
		podName = "local"
	}

	log.Printf("[%s] Connecting to RabbitMQ...", podName)

	// Retry connection sampai RabbitMQ ready
	var conn *amqp.Connection
	var err error
	for i := 0; i < 30; i++ {
		conn, err = amqp.Dial(rabbitURL)
		if err == nil {
			break
		}
		log.Printf("[%s] Waiting for RabbitMQ... (%d/30)", podName, i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Buat channel
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open channel: %v", err)
	}
	defer ch.Close()

	// Declare exchange (tempat routing messages)
	err = ch.ExchangeDeclare(
		"messages", // nama exchange
		"direct",   // type: direct = routing by key
		true,       // durable (survive restart)
		false,      // auto-delete
		false,      // internal
		false,      // no-wait
		nil,        // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	// Declare queue (tempat menyimpan messages)
	queue, err := ch.QueueDeclare(
		"task_queue", // nama queue
		true,         // durable (survive restart)
		false,        // auto-delete
		false,        // exclusive
		false,        // no-wait
		nil,          // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Bind queue ke exchange (hubungkan keduanya)
	err = ch.QueueBind(
		queue.Name, // nama queue
		"task",     // routing key
		"messages", // nama exchange
		false,      // no-wait
		nil,        // arguments
	)
	if err != nil {
		log.Fatalf("Failed to bind queue: %v", err)
	}

	// QoS: ambil 1 message pada satu waktu (supaya queue depth terukur KEDA)
	err = ch.Qos(1, 0, false)
	if err != nil {
		log.Fatalf("Failed to set QoS: %v", err)
	}

	// Consume messages dari queue (manual ack)
	msgs, err := ch.Consume(
		queue.Name, // queue name
		"",         // consumer tag (auto-generated)
		false,      // auto-ack = FALSE (manual acknowledge)
		false,      // exclusive
		false,      // no-local
		false,      // no-wait
		nil,        // arguments
	)
	if err != nil {
		log.Fatalf("Failed to consume: %v", err)
	}

	log.Printf("[%s] ✅ Ready! Waiting for messages...", podName)

	// Process messages (blocking)
	for msg := range msgs {
		log.Printf("[%s] 📥 Received: %s", podName, msg.Body)

		// Simulasi processing 3 detik (supaya queue menumpuk)
		time.Sleep(3 * time.Second)

		// Manual acknowledge setelah selesai processing
		msg.Ack(false)
		log.Printf("[%s] ✅ Done processing: %s", podName, msg.Body)
	}
}

