#!/usr/bin/env python3
"""
Publisher script for KEDA auto-scaling demo.
Sends messages to RabbitMQ every 15 seconds.
"""
import pika
import time
import os
from datetime import datetime

RABBITMQ_HOST = os.getenv("RABBITMQ_HOST", "rabbitmq")
RABBITMQ_USER = os.getenv("RABBITMQ_USER", "guest")
RABBITMQ_PASS = os.getenv("RABBITMQ_PASS", "guest")
QUEUE_NAME = os.getenv("QUEUE_NAME", "task_queue")
EXCHANGE_NAME = os.getenv("EXCHANGE_NAME", "messages")
ROUTING_KEY = os.getenv("ROUTING_KEY", "task")
MESSAGE_COUNT = int(os.getenv("MESSAGE_COUNT", "15"))
INTERVAL_SECONDS = int(os.getenv("INTERVAL_SECONDS", "15"))


def send_messages():
    """Send a batch of messages to RabbitMQ."""
    try:
        credentials = pika.PlainCredentials(RABBITMQ_USER, RABBITMQ_PASS)
        connection = pika.BlockingConnection(
            pika.ConnectionParameters(RABBITMQ_HOST, credentials=credentials)
        )
        channel = connection.channel()
        
        # Declare exchange (sama seperti di consumer)
        channel.exchange_declare(
            exchange=EXCHANGE_NAME,
            exchange_type="direct",
            durable=True
        )
        
        # Declare queue (sama seperti di consumer)
        channel.queue_declare(queue=QUEUE_NAME, durable=True)
        
        # Bind queue ke exchange
        channel.queue_bind(
            queue=QUEUE_NAME,
            exchange=EXCHANGE_NAME,
            routing_key=ROUTING_KEY
        )

        print(f"\n⏰ [{datetime.now().strftime('%H:%M:%S')}] Sending {MESSAGE_COUNT} messages...")
        
        for i in range(1, MESSAGE_COUNT + 1):
            message = f"Task {i} at {datetime.now().isoformat()}"
            channel.basic_publish(
                exchange=EXCHANGE_NAME,
                routing_key=ROUTING_KEY,
                body=message,
                properties=pika.BasicProperties(delivery_mode=2),  # Persistent
            )
            print(f"  📤 Sent: Task {i}")

        connection.close()
        print("  ✅ Batch complete!")
        
    except Exception as e:
        print(f"❌ Error: {e}")


def main():
    print(f"🚀 Publisher started")
    print(f"   - RabbitMQ: {RABBITMQ_HOST}")
    print(f"   - Queue: {QUEUE_NAME}")
    print(f"   - Messages per batch: {MESSAGE_COUNT}")
    print(f"   - Interval: {INTERVAL_SECONDS}s")
    
    while True:
        send_messages()
        time.sleep(INTERVAL_SECONDS)


if __name__ == "__main__":
    main()
