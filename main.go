package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	mqttlib "github.com/eclipse/paho.mqtt.golang"

	"github.com/ChrisOboe/hassc/internal/button"
	"github.com/ChrisOboe/hassc/internal/config"
	"github.com/ChrisOboe/hassc/internal/dbus"
	"github.com/ChrisOboe/hassc/internal/discovery"
	"github.com/ChrisOboe/hassc/internal/mqtt"
	"github.com/ChrisOboe/hassc/internal/sensor"
)

func main() {
	configPath := flag.String("config", "", "Path to config JSON file")
	broker := flag.String("broker", "", "MQTT broker host (required)")
	port := flag.Int("port", 1883, "MQTT broker port")
	username := flag.String("username", "", "MQTT username")
	password := flag.String("password", "", "MQTT password")
	tls := flag.Bool("tls", false, "Enable TLS for MQTT connection")
	flag.Parse()

	if *configPath == "" {
		slog.Error("missing required flag -config")
		os.Exit(1)
	}
	if *broker == "" {
		slog.Error("missing required flag -broker")
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	if err := cfg.Validate(); err != nil {
		slog.Error("invalid config", "error", err)
		os.Exit(1)
	}

	slog.Info("config loaded",
		"device_name", cfg.Device.Name,
		"device_unique_id", cfg.Device.UniqueID,
		"buttons", len(cfg.Buttons),
		"file_sensors", len(cfg.FileSensors),
		"dbus_buttons", len(cfg.DbusButtons),
		"dbus_sensors", len(cfg.DbusSensors),
	)

	mqttCfg := mqtt.Config{
		Broker:   *broker,
		Port:     *port,
		Username: *username,
		Password: *password,
		TLS:      *tls,
	}

	clientID := fmt.Sprintf("hassc-%s", cfg.Device.UniqueID)
	client, err := mqtt.NewClient(mqttCfg, clientID,
		discovery.AvailabilityTopic(cfg.Device.UniqueID), "offline")
	if err != nil {
		slog.Error("failed to create MQTT client", "error", err)
		os.Exit(1)
	}

	if err := client.Connect(); err != nil {
		slog.Error("failed to connect to MQTT broker", "error", err)
		os.Exit(1)
	}
	defer client.Close(discovery.AvailabilityTopic(cfg.Device.UniqueID))

	disco, err := discovery.BuildPayload(cfg)
	if err != nil {
		slog.Error("failed to build discovery payload", "error", err)
		os.Exit(1)
	}

	discoBytes, _ := disco.Marshal()
	if err := client.Publish(discovery.DiscoveryTopic(cfg.Device.UniqueID), 1, true, discoBytes); err != nil {
		slog.Error("failed to publish discovery", "error", err)
		os.Exit(1)
	}
	slog.Info("discovery published")

	if err := client.Subscribe(discovery.BirthTopic(), 1, func(topic string, payload []byte) {
		if string(payload) == discovery.BirthPayload() {
			slog.Info("HA birth message received, re-publishing discovery")
			_ = client.Publish(discovery.DiscoveryTopic(cfg.Device.UniqueID), 1, true, discoBytes)
		}
	}); err != nil {
		slog.Error("failed to subscribe to birth topic", "error", err)
		os.Exit(1)
	}

	_ = client.Publish(discovery.AvailabilityTopic(cfg.Device.UniqueID), 1, true, []byte("online"))

	client.AddReconnectAction(func(client mqttlib.Client) {
		client.Publish(discovery.AvailabilityTopic(cfg.Device.UniqueID), 1, true, "online")
		client.Publish(discovery.DiscoveryTopic(cfg.Device.UniqueID), 1, true, discoBytes)
	})

	buttonRunner := button.NewProgramRunner(client, cfg.Device.UniqueID, cfg.Buttons)
	if err := buttonRunner.Start(); err != nil {
		slog.Error("failed to start button runner", "error", err)
		os.Exit(1)
	}

	fileWatcher, err := sensor.NewFileWatcher(client, cfg.Device.UniqueID, cfg.FileSensors)
	if err != nil {
		slog.Error("failed to create file watcher", "error", err)
		os.Exit(1)
	}
	fileWatcher.Start()
	defer fileWatcher.Stop()

	dbusMgr := dbus.NewManager(client, cfg.Device.UniqueID, cfg.DbusButtons, cfg.DbusSensors)
	dbusMgr.Start()
	defer dbusMgr.Stop()

	slog.Info("hassc started", "broker", fmt.Sprintf("%s:%d", *broker, *port))

	select {}
}
