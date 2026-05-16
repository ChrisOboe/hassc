package discovery

import (
	"encoding/json"

	"github.com/ChrisOboe/hassc/internal/config"
)

type DeviceDiscovery struct {
	Device            DeviceInfo                 `json:"dev"`
	Origin            OriginInfo                 `json:"o"`
	Components        map[string]ComponentConfig `json:"cmps"`
	StateTopic        string                     `json:"state_topic,omitempty"`
	CommandTopic      string                     `json:"cmd_t,omitempty"`
	AvailabilityTopic string                     `json:"avty_t,omitempty"`
	QoS               int                        `json:"qos"`
}

type DeviceInfo struct {
	Identifiers  []string `json:"ids"`
	Name         string   `json:"name"`
	Manufacturer string   `json:"mf,omitempty"`
	Model        string   `json:"mdl,omitempty"`
	SoftwareVer  string   `json:"sw,omitempty"`
}

type OriginInfo struct {
	Name  string `json:"name"`
	SWVer string `json:"sw,omitempty"`
	URL   string `json:"url,omitempty"`
}

type ComponentConfig struct {
	Platform     string `json:"p"`
	Name         string `json:"name,omitempty"`
	UniqueID     string `json:"unique_id,omitempty"`
	CommandTopic string `json:"cmd_t,omitempty"`
	StateTopic   string `json:"stat_t,omitempty"`
	DeviceClass  string `json:"dev_cla,omitempty"`
	EntityCat    string `json:"ent_cat,omitempty"`
	PayloadPress string `json:"pl_prs,omitempty"`
}

func TopicPrefix(uniqueID string) string {
	return "hassc/" + uniqueID
}

func DiscoveryTopic(uniqueID string) string {
	return "homeassistant/device/" + uniqueID + "/config"
}

func BirthTopic() string {
	return "homeassistant/status"
}

func BirthPayload() string {
	return "online"
}

func AvailabilityTopic(uniqueID string) string {
	return "hassc/" + uniqueID + "/availability"
}

func ButtonCommandTopic(uniqueID, buttonID string) string {
	return "hassc/" + uniqueID + "/button/" + buttonID + "/command"
}

func SensorStateTopic(uniqueID, sensorID string) string {
	return "hassc/" + uniqueID + "/sensor/" + sensorID + "/state"
}

func BuildPayload(cfg *config.Config) (*DeviceDiscovery, error) {
	components := make(map[string]ComponentConfig)

	for _, b := range cfg.Buttons {
		components[b.ID] = ComponentConfig{
			Platform:     "button",
			Name:         b.Name,
			UniqueID:     cfg.Device.UniqueID + "_" + b.ID,
			CommandTopic: ButtonCommandTopic(cfg.Device.UniqueID, b.ID),
			PayloadPress: "PRESS",
		}
	}

	for _, s := range cfg.FileSensors {
		components[s.ID] = ComponentConfig{
			Platform:   "sensor",
			Name:       s.Name,
			UniqueID:   cfg.Device.UniqueID + "_" + s.ID,
			StateTopic: SensorStateTopic(cfg.Device.UniqueID, s.ID),
		}
	}

	for _, b := range cfg.DbusButtons {
		components[b.ID] = ComponentConfig{
			Platform:     "button",
			Name:         b.Name,
			UniqueID:     cfg.Device.UniqueID + "_" + b.ID,
			CommandTopic: ButtonCommandTopic(cfg.Device.UniqueID, b.ID),
			PayloadPress: "PRESS",
		}
	}

	for _, s := range cfg.DbusSensors {
		components[s.ID] = ComponentConfig{
			Platform:   "sensor",
			Name:       s.Name,
			UniqueID:   cfg.Device.UniqueID + "_" + s.ID,
			StateTopic: SensorStateTopic(cfg.Device.UniqueID, s.ID),
		}
	}

	return &DeviceDiscovery{
		Device: DeviceInfo{
			Identifiers:  []string{cfg.Device.UniqueID},
			Name:         cfg.Device.Name,
			Manufacturer: "hassc",
			Model:        "hassc",
			SoftwareVer:  "0.1.0",
		},
		Origin: OriginInfo{
			Name:  "hassc",
			SWVer: "0.1.0",
			URL:   "https://github.com/ChrisOboe/hassc",
		},
		Components:        components,
		AvailabilityTopic: AvailabilityTopic(cfg.Device.UniqueID),
		QoS:               1,
	}, nil
}

func (d *DeviceDiscovery) Marshal() ([]byte, error) {
	return json.Marshal(d)
}
