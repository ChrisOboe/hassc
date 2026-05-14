package mqtt

import "testing"

func TestNewClient(t *testing.T) {
	cfg := Config{
		Broker:   "localhost",
		Port:     1883,
		Username: "",
		Password: "",
		TLS:      false,
	}

	client, err := NewClient(cfg, "test-client", "", "")
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}
	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.broker != "tcp://localhost:1883" {
		t.Errorf("expected broker tcp://localhost:1883, got %s", client.broker)
	}
	if client.opts == nil {
		t.Fatal("expected non-nil opts")
	}
}

func TestNewClientWithTLS(t *testing.T) {
	cfg := Config{
		Broker:   "mqtt.example.com",
		Port:     8883,
		Username: "",
		Password: "",
		TLS:      true,
	}

	client, err := NewClient(cfg, "test-tls", "", "")
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}
	if client.broker != "ssl://mqtt.example.com:8883" {
		t.Errorf("expected broker ssl://mqtt.example.com:8883, got %s", client.broker)
	}
}

func TestNewClientWithAuth(t *testing.T) {
	cfg := Config{
		Broker:   "broker",
		Port:     1883,
		Username: "user",
		Password: "pass",
	}

	client, err := NewClient(cfg, "test-auth", "will/topic", "offline")
	if err != nil {
		t.Fatalf("NewClient error: %v", err)
	}
	if client == nil {
		t.Fatal("expected non-nil client")
	}

	opts := client.opts
	if opts.Username != "user" {
		t.Errorf("expected username 'user', got %s", opts.Username)
	}
	if opts.Password != "pass" {
		t.Errorf("expected password 'pass'")
	}
}

func TestInterfaceSatisfied(t *testing.T) {
	var _ PublisherSubscriber = (*Client)(nil)
}
