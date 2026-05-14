package discovery

import (
	"encoding/json"
	"testing"

	"github.com/ChrisOboe/hassc/internal/config"
)

func TestTopicFuncs(t *testing.T) {
	uid := "mydevice"

	if got := TopicPrefix(uid); got != "hassc/mydevice" {
		t.Errorf("TopicPrefix = %q, want %q", got, "hassc/mydevice")
	}
	if got := DiscoveryTopic(uid); got != "homeassistant/device/mydevice/config" {
		t.Errorf("DiscoveryTopic = %q, want %q", got, "homeassistant/device/mydevice/config")
	}
	if got := BirthTopic(); got != "homeassistant/status" {
		t.Errorf("BirthTopic = %q, want %q", got, "homeassistant/status")
	}
	if got := BirthPayload(); got != "online" {
		t.Errorf("BirthPayload = %q, want %q", got, "online")
	}
	if got := AvailabilityTopic(uid); got != "hassc/mydevice/availability" {
		t.Errorf("AvailabilityTopic = %q, want %q", got, "hassc/mydevice/availability")
	}
	if got := ButtonCommandTopic(uid, "btn1"); got != "hassc/mydevice/button/btn1/command" {
		t.Errorf("ButtonCommandTopic = %q, want %q", got, "hassc/mydevice/button/btn1/command")
	}
	if got := SensorStateTopic(uid, "sensor1"); got != "hassc/mydevice/sensor/sensor1/state" {
		t.Errorf("SensorStateTopic = %q, want %q", got, "hassc/mydevice/sensor/sensor1/state")
	}
}

func TestBuildPayloadEmpty(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "test",
			UniqueID: "test",
		},
	}

	disco, err := BuildPayload(cfg)
	if err != nil {
		t.Fatalf("BuildPayload error: %v", err)
	}

	if disco.Device.Name != "test" {
		t.Errorf("device name = %q, want %q", disco.Device.Name, "test")
	}
	if len(disco.Device.Identifiers) != 1 || disco.Device.Identifiers[0] != "test" {
		t.Errorf("device identifiers = %v, want [test]", disco.Device.Identifiers)
	}
	if disco.Device.Manufacturer != "hassc" {
		t.Errorf("manufacturer = %q, want hassc", disco.Device.Manufacturer)
	}
	if disco.Origin.Name != "hassc" {
		t.Errorf("origin name = %q, want hassc", disco.Origin.Name)
	}
	if disco.QoS != 1 {
		t.Errorf("qos = %d, want 1", disco.QoS)
	}
	if len(disco.Components) != 0 {
		t.Errorf("expected 0 components, got %d", len(disco.Components))
	}
}

func TestBuildPayloadWithButtons(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "dev",
			UniqueID: "dev1",
		},
		Buttons: []config.ButtonConfig{
			{ID: "btn1", Name: "Button 1", Program: "/bin/true", TimeoutMs: 5000},
			{ID: "btn2", Name: "Button 2", Program: "/bin/echo", TimeoutMs: 10000},
		},
	}

	disco, err := BuildPayload(cfg)
	if err != nil {
		t.Fatalf("BuildPayload error: %v", err)
	}

	if len(disco.Components) != 2 {
		t.Fatalf("expected 2 components, got %d", len(disco.Components))
	}

	btn1, ok := disco.Components["btn1"]
	if !ok {
		t.Fatal("btn1 not found in components")
	}
	if btn1.Platform != "button" {
		t.Errorf("btn1 platform = %q, want button", btn1.Platform)
	}
	if btn1.Name != "Button 1" {
		t.Errorf("btn1 name = %q, want Button 1", btn1.Name)
	}
	if btn1.UniqueID != "dev1_btn1" {
		t.Errorf("btn1 unique_id = %q, want dev1_btn1", btn1.UniqueID)
	}
	if btn1.CommandTopic != "hassc/dev1/button/btn1/command" {
		t.Errorf("btn1 command_topic = %q", btn1.CommandTopic)
	}
	if btn1.PayloadPress != "PRESS" {
		t.Errorf("btn1 payload_press = %q, want PRESS", btn1.PayloadPress)
	}

	btn2, ok := disco.Components["btn2"]
	if !ok {
		t.Fatal("btn2 not found in components")
	}
	if btn2.Platform != "button" {
		t.Errorf("btn2 platform = %q, want button", btn2.Platform)
	}
}

func TestBuildPayloadWithFileSensors(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "dev",
			UniqueID: "dev1",
		},
		FileSensors: []config.FileSensor{
			{ID: "load", Name: "Load", Path: "/proc/loadavg"},
		},
	}

	disco, err := BuildPayload(cfg)
	if err != nil {
		t.Fatalf("BuildPayload error: %v", err)
	}

	if len(disco.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(disco.Components))
	}

	s, ok := disco.Components["load"]
	if !ok {
		t.Fatal("load sensor not found in components")
	}
	if s.Platform != "sensor" {
		t.Errorf("sensor platform = %q, want sensor", s.Platform)
	}
	if s.UniqueID != "dev1_load" {
		t.Errorf("sensor unique_id = %q, want dev1_load", s.UniqueID)
	}
	if s.StateTopic != "hassc/dev1/sensor/load/state" {
		t.Errorf("sensor state_topic = %q", s.StateTopic)
	}
}

func TestBuildPayloadCombined(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "dev",
			UniqueID: "dev1",
		},
		Buttons: []config.ButtonConfig{
			{ID: "btn1", Name: "Btn", Program: "/bin/true"},
		},
		FileSensors: []config.FileSensor{
			{ID: "sensor1", Name: "Sensor", Path: "/dev/null"},
		},
	}

	disco, err := BuildPayload(cfg)
	if err != nil {
		t.Fatalf("BuildPayload error: %v", err)
	}

	if len(disco.Components) != 2 {
		t.Errorf("expected 2 components, got %d", len(disco.Components))
	}
}

func TestBuildPayloadWithDbusComponents(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "dev",
			UniqueID: "dev1",
		},
		DbusButtons: []config.DbusButtonConfig{
			{ID: "db1", Name: "DB1", Bus: "system", Service: "org.ex", ObjectPath: "/org/ex", Interface: "org.ex.I", Method: "Do"},
		},
		DbusSensors: []config.DbusSensorConfig{
			{ID: "ds1", Name: "DS1", Bus: "system", Service: "org.ex", ObjectPath: "/org/ex", Interface: "org.ex.I", Property: "P"},
		},
	}

	disco, err := BuildPayload(cfg)
	if err != nil {
		t.Fatalf("BuildPayload error: %v", err)
	}

	if len(disco.Components) != 2 {
		t.Errorf("expected 2 components, got %d", len(disco.Components))
	}

	btn, ok := disco.Components["db1"]
	if !ok {
		t.Fatal("db1 not found")
	}
	if btn.Platform != "button" {
		t.Errorf("db1 platform = %q, want button", btn.Platform)
	}
	if btn.UniqueID != "dev1_db1" {
		t.Errorf("db1 unique_id = %q, want dev1_db1", btn.UniqueID)
	}

	s, ok := disco.Components["ds1"]
	if !ok {
		t.Fatal("ds1 not found")
	}
	if s.Platform != "sensor" {
		t.Errorf("ds1 platform = %q, want sensor", s.Platform)
	}
	if s.UniqueID != "dev1_ds1" {
		t.Errorf("ds1 unique_id = %q, want dev1_ds1", s.UniqueID)
	}
}

func TestBuildPayloadAllTypes(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "dev",
			UniqueID: "dev1",
		},
		Buttons: []config.ButtonConfig{
			{ID: "btn", Name: "Btn", Program: "/bin/true"},
		},
		FileSensors: []config.FileSensor{
			{ID: "fs", Name: "FS", Path: "/dev/null"},
		},
		DbusButtons: []config.DbusButtonConfig{
			{ID: "dbb", Name: "DBB", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Method: "m"},
		},
		DbusSensors: []config.DbusSensorConfig{
			{ID: "dbs", Name: "DBS", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Property: "p"},
		},
	}

	disco, err := BuildPayload(cfg)
	if err != nil {
		t.Fatalf("BuildPayload error: %v", err)
	}

	if len(disco.Components) != 4 {
		t.Errorf("expected 4 components, got %d", len(disco.Components))
	}
}

func TestMarshal(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "t",
			UniqueID: "t",
		},
	}

	disco, _ := BuildPayload(cfg)
	data, err := disco.Marshal()
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	dev, ok := result["dev"].(map[string]interface{})
	if !ok {
		t.Fatal("dev not found in marshaled JSON")
	}
	if dev["name"] != "t" {
		t.Errorf("dev.name = %v, want t", dev["name"])
	}
	if result["qos"] != float64(1) {
		t.Errorf("qos = %v, want 1", result["qos"])
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	cfg := &config.Config{
		Device: config.DeviceConfig{
			Name:     "testdev",
			UniqueID: "testdev",
		},
		Buttons: []config.ButtonConfig{
			{ID: "b1", Name: "B1", Program: "/bin/true"},
		},
		FileSensors: []config.FileSensor{
			{ID: "s1", Name: "S1", Path: "/dev/null"},
		},
	}

	disco, _ := BuildPayload(cfg)
	data, _ := disco.Marshal()

	var parsed DeviceDiscovery
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if parsed.Device.Name != "testdev" {
		t.Errorf("round-trip device name mismatch")
	}
	if len(parsed.Components) != 2 {
		t.Errorf("round-trip components count mismatch: %d", len(parsed.Components))
	}
}
