package realtime

import (
	"context"
	"encoding/json"
	"log"

	"github.com/redis/go-redis/v9"
)

// func StartSubscriber(ctx context.Context, client *redis.Client, hub *Hub) {
// 	pubsub := client.Subscribe(ctx, "poll:updates")
// 	defer pubsub.Close()

// 	ch := pubsub.Channel()

// 	for {
// 		select {
// 		case <-ctx.Done():
// 			return

// 		case message, ok := <-ch:
// 			if !ok {
// 				return
// 			}

// 			var event struct {
// 				PollID string `json:"poll_id"`
// 			}

// 			if err := json.Unmarshal([]byte(message.Payload), &event); err != nil {
// 				log.Println("Invalid Redis event:", err)
// 				continue
// 			}

// 			hub.Broadcast(event.PollID, []byte(message.Payload))
// 		}
// 	}
// }

func StartSubscriber(ctx context.Context, client *redis.Client, hub *Hub) {
	pubsub := client.Subscribe(ctx, "poll:updates")
	defer pubsub.Close()

	// Confirm Redis subscription before processing messages.
	_, err := pubsub.Receive(ctx)
	if err != nil {
		log.Println("Redis subscription failed:", err)
		return
	}

	log.Println("Subscribed successfully to Redis channel: poll:updates")

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			log.Println("Redis subscriber stopped")
			return

		case message, ok := <-ch:
			if !ok {
				log.Println("Redis Pub/Sub channel closed")
				return
			}

			log.Println("Redis event received:", message.Payload)

			var event struct {
				PollID string `json:"poll_id"`
			}

			if err := json.Unmarshal([]byte(message.Payload), &event); err != nil {
				log.Println("Invalid Redis event:", err)
				continue
			}

			if event.PollID == "" {
				log.Println("Redis event has empty poll_id")
				continue
			}

			log.Println("Broadcasting event to poll:", event.PollID)

			hub.Broadcast(event.PollID, []byte(message.Payload))
		}
	}
}
