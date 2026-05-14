package dbus

import (
	"testing"

	"github.com/ChrisOboe/hassc/internal/config"
)

func TestNewManager(t *testing.T) {
	m := NewManager(nil, "dev1", nil, nil)
	if m == nil {
		t.Fatal("expected non-nil manager")
	}
	if m.uniqID != "dev1" {
		t.Errorf("expected uniqID 'dev1', got %q", m.uniqID)
	}
}

func TestNewManagerWithConfigs(t *testing.T) {
	buttons := []config.DbusButtonConfig{
		{ID: "b1", Bus: "system", Service: "s", ObjectPath: "/o", Interface: "i", Method: "m"},
	}
	sensors := []config.DbusSensorConfig{
		{ID: "s1", Bus: "session", Service: "s", ObjectPath: "/o", Interface: "i", Property: "p"},
	}
	m := NewManager(nil, "dev1", buttons, sensors)
	if len(m.buttonCfgs) != 1 {
		t.Errorf("expected 1 button cfg, got %d", len(m.buttonCfgs))
	}
	if len(m.sensorCfgs) != 1 {
		t.Errorf("expected 1 sensor cfg, got %d", len(m.sensorCfgs))
	}
}

func TestGetBusInvalid(t *testing.T) {
	m := NewManager(nil, "dev1", nil, nil)
	_, err := m.getBus("invalid")
	if err == nil {
		t.Error("expected error for invalid bus")
	}
}
