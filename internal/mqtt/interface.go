package mqtt

type PublisherSubscriber interface {
	Publish(topic string, qos byte, retained bool, payload []byte) error
	Subscribe(topic string, qos byte, handler func(topic string, payload []byte)) error
	IsConnected() bool
}

var _ PublisherSubscriber = (*Client)(nil)
