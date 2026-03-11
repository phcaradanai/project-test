package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	mqttclient "github.com/eclipse/paho.mqtt.golang"
	"project-test/internal/domain"
)

type mqttPublisher struct {
	client mqttclient.Client
}

// NewMQTTPublisher creates a new MQTT event publisher
func NewMQTTPublisher(brokerURL string, clientID string) (domain.EventPublisher, error) {
	opts := mqttclient.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)

	client := mqttclient.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("failed to connect to MQTT broker: %w", token.Error())
	}

	log.Printf("Connected to MQTT Broker at %s", brokerURL)
	return &mqttPublisher{client: client}, nil
}

func (p *mqttPublisher) Publish(ctx context.Context, topic string, event interface{}) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	token := p.client.Publish(topic, 1, false, payload)
	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("failed to publish event to topic %s: %w", topic, token.Error())
	}

	log.Printf("Published event to topic: %s", topic)
	return nil
}
