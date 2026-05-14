package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Device      DeviceConfig       `json:"device"`
	Buttons     []ButtonConfig     `json:"buttons"`
	FileSensors []FileSensor       `json:"file_sensors"`
	DbusButtons []DbusButtonConfig `json:"dbus_buttons"`
	DbusSensors []DbusSensorConfig `json:"dbus_sensors"`
}

type DeviceConfig struct {
	Name     string `json:"name"`
	UniqueID string `json:"unique_id"`
}

type ButtonConfig struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Program   string   `json:"program"`
	Args      []string `json:"args"`
	TimeoutMs int      `json:"timeout_ms"`
}

type FileSensor struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Path           string `json:"path"`
	ReadIntervalMs int    `json:"read_interval_ms"`
}

type DbusButtonConfig struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Bus        string   `json:"bus"`
	Service    string   `json:"service"`
	ObjectPath string   `json:"object_path"`
	Interface  string   `json:"interface"`
	Method     string   `json:"method"`
	Args       []string `json:"args"`
}

type DbusSensorConfig struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Bus            string `json:"bus"`
	Service        string `json:"service"`
	ObjectPath     string `json:"object_path"`
	Interface      string `json:"interface"`
	Property       string `json:"property"`
	ReadIntervalMs int    `json:"read_interval_ms"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config JSON: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.Device.Name == "" {
		return fmt.Errorf("device.name is required")
	}
	if c.Device.UniqueID == "" {
		return fmt.Errorf("device.unique_id is required")
	}
	if !validTopicID(c.Device.UniqueID) {
		return fmt.Errorf("device.unique_id must match [a-zA-Z0-9_-]+")
	}

	for i := range c.Buttons {
		b := &c.Buttons[i]
		if b.ID == "" {
			return fmt.Errorf("buttons[%d].id is required", i)
		}
		if b.Name == "" {
			b.Name = b.ID
		}
		if b.Program == "" {
			return fmt.Errorf("buttons[%d].program is required", i)
		}
		if b.TimeoutMs == 0 {
			b.TimeoutMs = 30000
		}
	}

	for i := range c.FileSensors {
		s := &c.FileSensors[i]
		if s.ID == "" {
			return fmt.Errorf("file_sensors[%d].id is required", i)
		}
		if s.Name == "" {
			s.Name = s.ID
		}
		if s.Path == "" {
			return fmt.Errorf("file_sensors[%d].path is required", i)
		}
	}

	for i := range c.DbusButtons {
		b := &c.DbusButtons[i]
		if b.ID == "" {
			return fmt.Errorf("dbus_buttons[%d].id is required", i)
		}
		if b.Name == "" {
			b.Name = b.ID
		}
		if b.Bus != "system" && b.Bus != "session" {
			return fmt.Errorf("dbus_buttons[%d].bus must be 'system' or 'session'", i)
		}
		if b.Service == "" {
			return fmt.Errorf("dbus_buttons[%d].service is required", i)
		}
		if b.ObjectPath == "" {
			return fmt.Errorf("dbus_buttons[%d].object_path is required", i)
		}
		if b.Interface == "" {
			return fmt.Errorf("dbus_buttons[%d].interface is required", i)
		}
		if b.Method == "" {
			return fmt.Errorf("dbus_buttons[%d].method is required", i)
		}
	}

	for i := range c.DbusSensors {
		s := &c.DbusSensors[i]
		if s.ID == "" {
			return fmt.Errorf("dbus_sensors[%d].id is required", i)
		}
		if s.Name == "" {
			s.Name = s.ID
		}
		if s.Bus != "system" && s.Bus != "session" {
			return fmt.Errorf("dbus_sensors[%d].bus must be 'system' or 'session'", i)
		}
		if s.Service == "" {
			return fmt.Errorf("dbus_sensors[%d].service is required", i)
		}
		if s.ObjectPath == "" {
			return fmt.Errorf("dbus_sensors[%d].object_path is required", i)
		}
		if s.Interface == "" {
			return fmt.Errorf("dbus_sensors[%d].interface is required", i)
		}
		if s.Property == "" {
			return fmt.Errorf("dbus_sensors[%d].property is required", i)
		}
	}

	return nil
}

func validTopicID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
