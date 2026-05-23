// Package mqtt provides an MQTT messaging module for Nexgou applications.
// It wraps github.com/eclipse/paho.mqtt.golang and implements queues.Queue.
//
// Configuration is read from environment variables:
//
//	MQTT_BROKER     — broker URL (default: "tcp://localhost:1883")
//	MQTT_CLIENT_ID  — client identifier (default: "nexgou")
//	MQTT_USERNAME   — optional username
//	MQTT_PASSWORD   — optional password
//	MQTT_CLEAN_SESSION — "true"/"false" (default: "true")
//	MQTT_QOS        — quality of service: 0, 1, or 2 (default: 1)
//
// Usage:
//
//	func NewSensorService(m *mqtt.MQTTService) *SensorService {
//	    m.Subscribe(ctx, "sensors/+/temperature", func(msg queues.Message) {
//	        fmt.Println(msg.Topic, string(msg.Payload))
//	    })
//	    m.Publish(ctx, "sensors/room1/temperature", []byte("22.5"))
//	}
package mqtt

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	gomqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/nexgou/server/src/config"
	"github.com/nexgou/server/src/logger"
	"github.com/nexgou/server/src/module/queues"
)

// mqttSub represents an active MQTT topic subscription.
type mqttSub struct {
	id    string
	topic string
}

func (s *mqttSub) ID() string    { return s.id }
func (s *mqttSub) Topic() string { return s.topic }

// MQTTService wraps a Paho MQTT client and exposes pub/sub operations.
// It is safe for concurrent use.
type MQTTService struct {
	client  gomqtt.Client
	qos     byte
	mu      sync.Mutex
	subsID  atomic.Uint64
	log     *logger.ScopedLogger
}

// NewMQTTService creates an MQTTService and connects to the MQTT broker.
// Depends on *config.ConfigService and *logger.LoggerService.
func NewMQTTService(cfg *config.ConfigService, log *logger.LoggerService) *MQTTService {
	broker := cfg.GetOrDefault("MQTT_BROKER", "tcp://localhost:1883")
	clientID := cfg.GetOrDefault("MQTT_CLIENT_ID", "nexgou")
	username := cfg.Get("MQTT_USERNAME")
	password := cfg.Get("MQTT_PASSWORD")
	cleanSession := cfg.GetBool("MQTT_CLEAN_SESSION", true)
	qos := byte(cfg.GetInt("MQTT_QOS", 1))
	if qos > 2 {
		qos = 1
	}

	svc := &MQTTService{
		qos: qos,
		log: log.WithContext("MQTTService"),
	}

	opts := gomqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetCleanSession(cleanSession).
		SetAutoReconnect(true).
		SetMaxReconnectInterval(30 * time.Second).
		SetConnectionLostHandler(func(_ gomqtt.Client, err error) {
			svc.log.Warn("MQTT connection lost", "err", err)
		}).
		SetOnConnectHandler(func(_ gomqtt.Client) {
			svc.log.Info("MQTT connected/reconnected")
		})

	if username != "" {
		opts.SetUsername(username)
	}
	if password != "" {
		opts.SetPassword(password)
	}

	client := gomqtt.NewClient(opts)
	token := client.Connect()
	if token.WaitTimeout(5*time.Second) && token.Error() != nil {
		svc.log.Warn("MQTT connect failed — service may be unavailable", "broker", broker, "err", token.Error())
	} else {
		svc.log.Info("connected", "broker", broker, "client_id", clientID)
	}
	svc.client = client
	return svc
}

// Client returns the underlying gomqtt.Client for advanced usage.
func (s *MQTTService) Client() gomqtt.Client { return s.client }

// Publish sends payload to the given MQTT topic.
// Supports MQTT wildcards in topic only for subscriptions, not for publish.
// Implements queues.Queue.
func (s *MQTTService) Publish(_ context.Context, topic string, payload []byte) error {
	token := s.client.Publish(topic, s.qos, false, payload)
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("mqtt: publish to %q timed out", topic)
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("mqtt: publish to %q: %w", topic, err)
	}
	s.log.Debug("published", "topic", topic, "bytes", len(payload))
	return nil
}

// PublishRetained publishes a retained message (broker stores last value).
func (s *MQTTService) PublishRetained(_ context.Context, topic string, payload []byte) error {
	token := s.client.Publish(topic, s.qos, true, payload)
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("mqtt: publish retained to %q timed out", topic)
	}
	return token.Error()
}

// Subscribe registers handler to receive messages on topic.
// MQTT topic filters support wildcards: + (single level), # (multi level).
// Implements queues.Queue.
func (s *MQTTService) Subscribe(_ context.Context, topic string, handler queues.MessageHandler) (queues.Subscription, error) {
	id := fmt.Sprintf("nexgou-mqtt-%d", s.subsID.Add(1))
	token := s.client.Subscribe(topic, s.qos, func(_ gomqtt.Client, msg gomqtt.Message) {
		payload := make([]byte, len(msg.Payload()))
		copy(payload, msg.Payload())
		handler(queues.Message{Topic: msg.Topic(), Payload: payload})
	})
	if !token.WaitTimeout(5 * time.Second) {
		return nil, fmt.Errorf("mqtt: subscribe to %q timed out", topic)
	}
	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("mqtt: subscribe to %q: %w", topic, err)
	}
	s.log.Debug("subscribed", "topic", topic, "id", id)
	return &mqttSub{id: id, topic: topic}, nil
}

// Unsubscribe removes a topic subscription.
// Implements queues.Queue.
func (s *MQTTService) Unsubscribe(sub queues.Subscription) error {
	token := s.client.Unsubscribe(sub.Topic())
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("mqtt: unsubscribe from %q timed out", sub.Topic())
	}
	return token.Error()
}

// Disconnect gracefully disconnects from the broker.
// quiesce is the number of milliseconds to wait for in-flight messages.
func (s *MQTTService) Disconnect(quiesce uint) {
	s.client.Disconnect(quiesce)
	s.log.Info("disconnected")
}

// Close disconnects from the broker with a 250ms quiesce period.
// Implements queues.Queue.
func (s *MQTTService) Close() error {
	s.Disconnect(250)
	return nil
}

// IsConnected returns true if the client is currently connected to the broker.
func (s *MQTTService) IsConnected() bool {
	return s.client.IsConnected()
}

// Ensure MQTTService satisfies the Queue interface at compile time.
var _ queues.Queue = (*MQTTService)(nil)
