package dbus

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ChrisOboe/hassc/internal/config"
	"github.com/ChrisOboe/hassc/internal/discovery"
	"github.com/ChrisOboe/hassc/internal/mqtt"
	"github.com/godbus/dbus/v5"
)

type Manager struct {
	client     mqtt.PublisherSubscriber
	uniqID     string
	buttonCfgs []config.DbusButtonConfig
	sensorCfgs []config.DbusSensorConfig
	conns      map[string]*dbus.Conn
	connsMu    sync.Mutex
	quit       chan struct{}
}

func NewManager(client mqtt.PublisherSubscriber, uniqID string,
	buttonCfgs []config.DbusButtonConfig, sensorCfgs []config.DbusSensorConfig) *Manager {
	return &Manager{
		client:     client,
		uniqID:     uniqID,
		buttonCfgs: buttonCfgs,
		sensorCfgs: sensorCfgs,
		conns:      make(map[string]*dbus.Conn),
		quit:       make(chan struct{}),
	}
}

func (m *Manager) Start() {
	for _, b := range m.buttonCfgs {
		go m.listenButton(b)
	}

	for _, s := range m.sensorCfgs {
		if s.ReadIntervalMs > 0 {
			go m.pollSensor(s)
		}
	}
}

func (m *Manager) Stop() {
	close(m.quit)
	m.connsMu.Lock()
	defer m.connsMu.Unlock()
	for bus, conn := range m.conns {
		if err := conn.Close(); err != nil {
			slog.Warn("failed to close D-Bus connection", "bus", bus, "error", err)
		}
	}
}

func (m *Manager) getBus(bus string) (*dbus.Conn, error) {
	m.connsMu.Lock()
	defer m.connsMu.Unlock()

	if conn, ok := m.conns[bus]; ok {
		return conn, nil
	}

	var conn *dbus.Conn
	var err error

	switch bus {
	case "system":
		conn, err = dbus.ConnectSystemBus()
	case "session":
		conn, err = dbus.ConnectSessionBus()
	default:
		return nil, fmt.Errorf("unknown bus: %s", bus)
	}

	if err != nil {
		return nil, fmt.Errorf("connecting to %s bus: %w", bus, err)
	}

	m.conns[bus] = conn
	return conn, nil
}

func (m *Manager) listenButton(cfg config.DbusButtonConfig) {
	topic := discovery.ButtonCommandTopic(m.uniqID, cfg.ID)

	if err := m.client.Subscribe(topic, 1, func(topic string, payload []byte) {
		if string(payload) != "PRESS" {
			return
		}
		go m.invokeMethod(cfg)
	}); err != nil {
		slog.Error("failed to subscribe to D-Bus button command topic", "button", cfg.ID, "error", err)
	}
}

func (m *Manager) invokeMethod(cfg config.DbusButtonConfig) {
	conn, err := m.getBus(cfg.Bus)
	if err != nil {
		slog.Error("D-Bus connection failed", "button", cfg.ID, "error", err)
		return
	}

	obj := conn.Object(cfg.Service, dbus.ObjectPath(cfg.ObjectPath))
	method := cfg.Interface + "." + cfg.Method

	intf := make([]interface{}, len(cfg.Args))
	for i, a := range cfg.Args {
		intf[i] = a
	}

	call := obj.Call(method, 0, intf...)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	select {
	case <-call.Done:
		if call.Err != nil {
			slog.Error("D-Bus method call failed", "button", cfg.ID, "method", cfg.Method, "error", call.Err)
		} else {
			slog.Info("D-Bus method called", "button", cfg.ID, "method", cfg.Method)
		}
	case <-ctx.Done():
		slog.Error("D-Bus method call timed out", "button", cfg.ID, "method", cfg.Method)
	}

	exitCodeTopic := discovery.SensorStateTopic(m.uniqID, cfg.ID+"_exit_code")
	exitCode := "0"
	if call.Err != nil {
		exitCode = "1"
	}
	_ = m.client.Publish(exitCodeTopic, 1, true, []byte(exitCode))
}

func (m *Manager) pollSensor(cfg config.DbusSensorConfig) {
	interval := time.Duration(cfg.ReadIntervalMs) * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.quit:
			return
		case <-ticker.C:
			m.readProperty(cfg)
		}
	}
}

func (m *Manager) readProperty(cfg config.DbusSensorConfig) {
	conn, err := m.getBus(cfg.Bus)
	if err != nil {
		slog.Warn("D-Bus connection failed for sensor", "sensor", cfg.ID, "error", err)
		return
	}

	obj := conn.Object(cfg.Service, dbus.ObjectPath(cfg.ObjectPath))
	v, err := obj.GetProperty(cfg.Interface + "." + cfg.Property)
	if err != nil {
		slog.Warn("failed to read D-Bus property", "sensor", cfg.ID, "property", cfg.Property, "error", err)
		return
	}

	value := fmt.Sprint(v.Value())

	topic := discovery.SensorStateTopic(m.uniqID, cfg.ID)
	if err := m.client.Publish(topic, 1, true, []byte(value)); err != nil {
		slog.Warn("failed to publish D-Bus property", "sensor", cfg.ID, "error", err)
	}
}
