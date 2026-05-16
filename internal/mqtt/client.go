package mqtt

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	mqttlib "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	client           mqttlib.Client
	broker           string
	opts             *mqttlib.ClientOptions
	mu               sync.Mutex
	reconnectActions []func(mqttlib.Client)
}

type Config struct {
	Broker   string
	Port     int
	Username string
	Password string
	TLS      bool
}

func NewClient(cfg Config, clientID string, willTopic, willPayload string) (*Client, error) {
	protocol := "tcp"
	if cfg.TLS {
		protocol = "ssl"
	}
	brokerURL := fmt.Sprintf("%s://%s:%d", protocol, cfg.Broker, cfg.Port)

	opts := mqttlib.NewClientOptions().
		AddBroker(brokerURL).
		SetClientID(clientID).
		SetCleanSession(false).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetMaxReconnectInterval(30 * time.Second).
		SetOrderMatters(false)

	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
	}
	if cfg.Password != "" {
		opts.SetPassword(cfg.Password)
	}

	if willTopic != "" {
		opts.SetWill(willTopic, willPayload, 1, true)
	}

	cl := &Client{
		opts:   opts,
		broker: brokerURL,
	}

	opts.SetOnConnectHandler(func(c mqttlib.Client) {
		slog.Info("MQTT connected", "broker", brokerURL)
		for _, action := range cl.reconnectActions {
			action(c)
		}
	})

	return cl, nil
}

func (c *Client) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.client = mqttlib.NewClient(c.opts)
	token := c.client.Connect()
	if !token.WaitTimeout(15 * time.Second) {
		return fmt.Errorf("MQTT connect timed out")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("MQTT connect: %w", err)
	}

	return nil
}

func (c *Client) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil && c.client.IsConnected() {
		c.client.Disconnect(500)
	}
}

func (c *Client) Close(offlineTopic string) {
	if offlineTopic != "" && c.IsConnected() {
		_ = c.Publish(offlineTopic, 1, true, []byte("offline"))
	}
	c.Disconnect()
}

func (c *Client) AddReconnectAction(fn func(mqttlib.Client)) {
	c.reconnectActions = append(c.reconnectActions, fn)
}

func (c *Client) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.client != nil && c.client.IsConnected()
}

func (c *Client) Publish(topic string, qos byte, retained bool, payload []byte) error {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("MQTT not connected")
	}

	token := client.Publish(topic, qos, retained, payload)
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("MQTT publish timed out")
	}
	return token.Error()
}

func (c *Client) Subscribe(topic string, qos byte, handler func(topic string, payload []byte)) error {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("MQTT not connected")
	}

	token := client.Subscribe(topic, qos, func(_ mqttlib.Client, msg mqttlib.Message) {
		handler(msg.Topic(), msg.Payload())
	})
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("MQTT subscribe timed out")
	}
	return token.Error()
}
