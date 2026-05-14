package button

import (
	"sync"
	"testing"
	"time"

	"github.com/ChrisOboe/hassc/internal/config"
)

type mockClient struct {
	mu        sync.Mutex
	published map[string][]mockPublish
	subs      map[string]func(topic string, payload []byte)
}

type mockPublish struct {
	topic    string
	payload  []byte
	qos      byte
	retained bool
}

func newMockClient() *mockClient {
	return &mockClient{
		published: make(map[string][]mockPublish),
		subs:      make(map[string]func(topic string, payload []byte)),
	}
}

func (m *mockClient) Publish(topic string, qos byte, retained bool, payload []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.published[topic] = append(m.published[topic], mockPublish{topic, payload, qos, retained})
	return nil
}

func (m *mockClient) Subscribe(topic string, qos byte, handler func(topic string, payload []byte)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subs[topic] = handler
	return nil
}

func (m *mockClient) IsConnected() bool { return true }

func (m *mockClient) triggerSub(topic, payload string) {
	m.mu.Lock()
	handler, ok := m.subs[topic]
	m.mu.Unlock()
	if ok {
		handler(topic, []byte(payload))
	}
}

func (m *mockClient) getPublished(topic string) []mockPublish {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.published[topic]
}

func TestNewProgramRunner(t *testing.T) {
	mc := newMockClient()
	configs := []config.ButtonConfig{
		{ID: "test", Name: "Test", Program: "true", TimeoutMs: 1000},
	}
	r := NewProgramRunner(mc, "dev1", configs)
	if r == nil {
		t.Fatal("expected non-nil runner")
	}
}

func TestProgramRunnerStart(t *testing.T) {
	mc := newMockClient()
	configs := []config.ButtonConfig{
		{ID: "btn1", Name: "Button 1", Program: "true", TimeoutMs: 1000},
	}
	r := NewProgramRunner(mc, "dev1", configs)
	if err := r.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	mc.triggerSub("hassc/dev1/button/btn1/command", "PRESS")

	time.Sleep(100 * time.Millisecond)

	pubs := mc.getPublished("hassc/dev1/sensor/btn1_exit_code/state")
	if len(pubs) == 0 {
		t.Error("expected exit code publish")
	} else if string(pubs[0].payload) != "0" {
		t.Errorf("expected exit code 0, got %s", pubs[0].payload)
	}
}

func TestProgramRunnerIgnoreNonPress(t *testing.T) {
	mc := newMockClient()
	configs := []config.ButtonConfig{
		{ID: "btn1", Name: "Button 1", Program: "true", TimeoutMs: 1000},
	}
	r := NewProgramRunner(mc, "dev1", configs)
	if err := r.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	mc.triggerSub("hassc/dev1/button/btn1/command", "NOT_PRESS")

	time.Sleep(50 * time.Millisecond)

	pubs := mc.getPublished("hassc/dev1/sensor/btn1_exit_code/state")
	if len(pubs) != 0 {
		t.Error("expected no publish for non-PRESS payload")
	}
}

func TestProgramRunnerDoubleRun(t *testing.T) {
	mc := newMockClient()
	configs := []config.ButtonConfig{
		{ID: "slow", Name: "Slow", Program: "sleep", Args: []string{"1"}, TimeoutMs: 5000},
	}
	r := NewProgramRunner(mc, "dev1", configs)
	if err := r.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	mc.triggerSub("hassc/dev1/button/slow/command", "PRESS")
	mc.triggerSub("hassc/dev1/button/slow/command", "PRESS")

	time.Sleep(200 * time.Millisecond)

	r.mu.Lock()
	count := len(r.active)
	r.mu.Unlock()

	if count > 1 {
		t.Errorf("expected at most 1 active run, got %d", count)
	}
}

func TestProgramRunnerCommandNotFound(t *testing.T) {
	mc := newMockClient()
	configs := []config.ButtonConfig{
		{ID: "nope", Name: "Nope", Program: "/nonexistent/binary", TimeoutMs: 1000},
	}
	r := NewProgramRunner(mc, "dev1", configs)
	if err := r.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	mc.triggerSub("hassc/dev1/button/nope/command", "PRESS")

	time.Sleep(200 * time.Millisecond)

	pubs := mc.getPublished("hassc/dev1/sensor/nope_exit_code/state")
	if len(pubs) > 0 {
		code := string(pubs[0].payload)
		if code == "0" {
			t.Error("expected non-zero exit code for nonexistent binary")
		}
	}
}

func TestProgramRunnerStdout(t *testing.T) {
	mc := newMockClient()
	configs := []config.ButtonConfig{
		{ID: "echo", Name: "Echo", Program: "echo", Args: []string{"hello"}, TimeoutMs: 5000},
	}
	r := NewProgramRunner(mc, "dev1", configs)
	if err := r.Start(); err != nil {
		t.Fatalf("Start error: %v", err)
	}

	mc.triggerSub("hassc/dev1/button/echo/command", "PRESS")

	time.Sleep(200 * time.Millisecond)

	pubs := mc.getPublished("hassc/dev1/sensor/echo/state")
	if len(pubs) > 0 {
		found := false
		for _, p := range pubs {
			if string(p.payload) == "hello" {
				found = true
			}
		}
		if !found {
			t.Error("expected 'hello' in published output")
		}
	}
}
