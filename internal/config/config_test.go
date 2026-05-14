package config

import (
	"os"
	"testing"
)

func TestValidateValid(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{
			Name:     "test",
			UniqueID: "test_device",
		},
		Buttons: []ButtonConfig{
			{ID: "btn1", Name: "Button 1", Program: "/bin/true", TimeoutMs: 5000},
		},
		FileSensors: []FileSensor{
			{ID: "sensor1", Name: "Sensor 1", Path: "/dev/null"},
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("expected valid config, got error: %v", err)
	}
}

func TestValidateMissingDeviceName(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{UniqueID: "test"},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing device name")
	}
}

func TestValidateMissingUniqueID(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test"},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing unique_id")
	}
}

func TestValidateBadUniqueID(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "bad id!"},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for invalid unique_id")
	}
}

func TestValidateMissingButtonID(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		Buttons: []ButtonConfig{
			{Name: "btn", Program: "/bin/true"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing button id")
	}
}

func TestValidateMissingButtonProgram(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		Buttons: []ButtonConfig{
			{ID: "btn1"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing button program")
	}
}

func TestValidateDefaults(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		Buttons: []ButtonConfig{
			{ID: "btn1", Program: "/bin/true"},
		},
		FileSensors: []FileSensor{
			{ID: "s1", Path: "/dev/null"},
		},
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Buttons[0].Name != "btn1" {
		t.Errorf("expected default name 'btn1', got %q", cfg.Buttons[0].Name)
	}
	if cfg.Buttons[0].TimeoutMs != 30000 {
		t.Errorf("expected default timeout 30000, got %d", cfg.Buttons[0].TimeoutMs)
	}
	if cfg.FileSensors[0].Name != "s1" {
		t.Errorf("expected default name 's1', got %q", cfg.FileSensors[0].Name)
	}
}

func TestValidateMissingFileSensorPath(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		FileSensors: []FileSensor{
			{ID: "s1"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing file sensor path")
	}
}

func TestLoadInvalidFile(t *testing.T) {
	_, err := Load("/nonexistent/path")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	tmp := t.TempDir()
	path := tmp + "/bad.json"
	_ = os.WriteFile(path, []byte("not json"), 0o644)
	_, err := Load(path)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestLoadValidJSON(t *testing.T) {
	tmp := t.TempDir()
	path := tmp + "/config.json"
	_ = os.WriteFile(path, []byte(`{
		"device": {"name": "test", "unique_id": "test"},
		"buttons": [{"id": "btn1", "program": "/bin/true"}],
		"file_sensors": [{"id": "s1", "path": "/dev/null"}]
	}`), 0o644)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Device.Name != "test" {
		t.Errorf("expected name 'test', got %q", cfg.Device.Name)
	}
	if len(cfg.Buttons) != 1 {
		t.Errorf("expected 1 button, got %d", len(cfg.Buttons))
	}
	if len(cfg.FileSensors) != 1 {
		t.Errorf("expected 1 file sensor, got %d", len(cfg.FileSensors))
	}
}

func TestValidateDbusButtonValid(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{
			Name:     "test",
			UniqueID: "test_device",
		},
		DbusButtons: []DbusButtonConfig{
			{
				ID: "db1", Name: "DB1", Bus: "system",
				Service: "org.example", ObjectPath: "/org/example",
				Interface: "org.example.Iface", Method: "Do",
			},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
}

func TestValidateDbusButtonMissingID(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		DbusButtons: []DbusButtonConfig{
			{Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Method: "m"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing D-Bus button id")
	}
}

func TestValidateDbusButtonDefaultName(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		DbusButtons: []DbusButtonConfig{
			{ID: "btn", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Method: "m"},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.DbusButtons[0].Name != "btn" {
		t.Errorf("expected default name 'btn', got %q", cfg.DbusButtons[0].Name)
	}
}

func TestValidateDbusButtonBadBus(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		DbusButtons: []DbusButtonConfig{
			{ID: "btn", Bus: "invalid", Service: "s", ObjectPath: "/o", Interface: "i", Method: "m"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for invalid bus")
	}
}

func TestValidateDbusButtonMissingFields(t *testing.T) {
	tests := []struct {
		name   string
		button DbusButtonConfig
	}{
		{"missing service", DbusButtonConfig{ID: "btn", Bus: "system", ObjectPath: "/o", Interface: "i", Method: "m"}},
		{"missing object_path", DbusButtonConfig{ID: "btn", Bus: "system", Service: "s", Interface: "i", Method: "m"}},
		{"missing interface", DbusButtonConfig{ID: "btn", Bus: "system", Service: "s", ObjectPath: "/o", Method: "m"}},
		{"missing method", DbusButtonConfig{ID: "btn", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Device:      DeviceConfig{Name: "test", UniqueID: "test"},
				DbusButtons: []DbusButtonConfig{tt.button},
			}
			if err := cfg.Validate(); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestValidateDbusSensorValid(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{
			Name:     "test",
			UniqueID: "test_device",
		},
		DbusSensors: []DbusSensorConfig{
			{
				ID: "ds1", Name: "DS1", Bus: "system",
				Service: "org.example", ObjectPath: "/org/example",
				Interface: "org.example.Iface", Property: "Prop",
			},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
}

func TestValidateDbusSensorMissingID(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		DbusSensors: []DbusSensorConfig{
			{Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Property: "p"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for missing D-Bus sensor id")
	}
}

func TestValidateDbusSensorDefaultName(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		DbusSensors: []DbusSensorConfig{
			{ID: "s1", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Property: "p"},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if cfg.DbusSensors[0].Name != "s1" {
		t.Errorf("expected default name 's1', got %q", cfg.DbusSensors[0].Name)
	}
}

func TestValidateDbusSensorBadBus(t *testing.T) {
	cfg := &Config{
		Device: DeviceConfig{Name: "test", UniqueID: "test"},
		DbusSensors: []DbusSensorConfig{
			{ID: "s1", Bus: "invalid", Service: "s", ObjectPath: "/o", Interface: "i", Property: "p"},
		},
	}
	if err := cfg.Validate(); err == nil {
		t.Error("expected error for invalid bus")
	}
}

func TestValidateDbusSensorMissingFields(t *testing.T) {
	tests := []struct {
		name   string
		sensor DbusSensorConfig
	}{
		{"missing service", DbusSensorConfig{ID: "s1", Bus: "system", ObjectPath: "/o", Interface: "i", Property: "p"}},
		{"missing object_path", DbusSensorConfig{ID: "s1", Bus: "system", Service: "s", Interface: "i", Property: "p"}},
		{"missing interface", DbusSensorConfig{ID: "s1", Bus: "system", Service: "s", ObjectPath: "/o", Property: "p"}},
		{"missing property", DbusSensorConfig{ID: "s1", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Device:      DeviceConfig{Name: "test", UniqueID: "test"},
				DbusSensors: []DbusSensorConfig{tt.sensor},
			}
			if err := cfg.Validate(); err == nil {
				t.Error("expected error")
			}
		})
	}
}
