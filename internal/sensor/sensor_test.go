package sensor

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ChrisOboe/hassc/internal/config"
)

type mockClient struct {
	mu        sync.Mutex
	published map[string][]mockPublish
	subs      map[string]func(string, []byte)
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
		subs:      make(map[string]func(string, []byte)),
	}
}

func (m *mockClient) Publish(topic string, qos byte, retained bool, payload []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.published[topic] = append(m.published[topic], mockPublish{topic, payload, qos, retained})
	return nil
}

func (m *mockClient) Subscribe(topic string, qos byte, handler func(string, []byte)) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subs[topic] = handler
	return nil
}

func (m *mockClient) IsConnected() bool { return true }

func (m *mockClient) getPublished(topic string) []mockPublish {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.published[topic]
}

func TestNewFileWatcher(t *testing.T) {
	mc := newMockClient()
	configs := []config.FileSensor{
		{ID: "s1", Name: "Sensor 1", Path: "/dev/null"},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	if w == nil {
		t.Fatal("expected non-nil watcher")
	}
	w.Stop()
}

func TestFileWatcherReadAndPublish(t *testing.T) {
	mc := newMockClient()

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")
	_ = os.WriteFile(path, []byte("line1\nline2\nline3"), 0o644)

	configs := []config.FileSensor{
		{ID: "s1", Name: "Sensor 1", Path: path},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.Start()
	defer w.Stop()

	time.Sleep(200 * time.Millisecond)

	expectedTopic := "hassc/dev1/sensor/s1/state"
	pubs := mc.getPublished(expectedTopic)
	if len(pubs) < 1 {
		t.Fatalf("expected at least 1 publish to %s, got %d", expectedTopic, len(pubs))
	}

	if string(pubs[0].payload) != "line3" {
		t.Errorf("expected last line 'line3', got %q", pubs[0].payload)
	}
}

func TestFileWatcherFileChange(t *testing.T) {
	mc := newMockClient()

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")
	_ = os.WriteFile(path, []byte("initial"), 0o644)

	configs := []config.FileSensor{
		{ID: "s1", Name: "Sensor 1", Path: path},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.Start()
	defer w.Stop()

	time.Sleep(200 * time.Millisecond)

	_ = os.WriteFile(path, []byte("updated\nline2"), 0o644)

	time.Sleep(500 * time.Millisecond)

	expectedTopic := "hassc/dev1/sensor/s1/state"
	pubs := mc.getPublished(expectedTopic)
	if len(pubs) < 2 {
		t.Fatalf("expected at least 2 publishes (initial + update), got %d", len(pubs))
	}

	lastPub := pubs[len(pubs)-1]
	if string(lastPub.payload) != "line2" {
		t.Errorf("expected last line 'line2', got %q", lastPub.payload)
	}
}

func TestFileWatcherMissingFile(t *testing.T) {
	mc := newMockClient()
	configs := []config.FileSensor{
		{ID: "missing", Name: "Missing", Path: "/nonexistent/file"},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.Start()
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	expectedTopic := "hassc/dev1/sensor/missing/state"
	pubs := mc.getPublished(expectedTopic)
	if len(pubs) != 0 {
		t.Error("expected no publish for missing file")
	}
}

func TestFileWatcherRetry(t *testing.T) {
	mc := newMockClient()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "later.txt")

	configs := []config.FileSensor{
		{ID: "later", Name: "Later", Path: path},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.retryInterval = 100 * time.Millisecond
	w.Start()
	defer w.Stop()

	time.Sleep(300 * time.Millisecond)

	_ = os.WriteFile(path, []byte("appeared"), 0o644)

	time.Sleep(400 * time.Millisecond)

	expectedTopic := "hassc/dev1/sensor/later/state"
	pubs := mc.getPublished(expectedTopic)
	if len(pubs) < 1 {
		t.Errorf("expected publish after file appeared, got %d", len(pubs))
	}
}

func TestFileWatcherDelete(t *testing.T) {
	mc := newMockClient()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "temp.txt")
	_ = os.WriteFile(path, []byte("temp"), 0o644)

	configs := []config.FileSensor{
		{ID: "temp", Name: "Temp", Path: path},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.Start()
	defer w.Stop()

	time.Sleep(200 * time.Millisecond)

	_ = os.Remove(path)

	time.Sleep(200 * time.Millisecond)
}

func TestFileWatcherEmpty(t *testing.T) {
	mc := newMockClient()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "empty.txt")
	_ = os.WriteFile(path, []byte(""), 0o644)

	configs := []config.FileSensor{
		{ID: "empty", Name: "Empty", Path: path},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.Start()
	defer w.Stop()

	time.Sleep(200 * time.Millisecond)

	expectedTopic := "hassc/dev1/sensor/empty/state"
	pubs := mc.getPublished(expectedTopic)
	if len(pubs) < 1 {
		t.Fatal("expected publish for empty file")
	}
	if string(pubs[0].payload) != "" {
		t.Errorf("expected empty payload, got %q", pubs[0].payload)
	}
}

func TestFileWatcherPolling(t *testing.T) {
	mc := newMockClient()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "poll.txt")
	_ = os.WriteFile(path, []byte("polled"), 0o644)

	configs := []config.FileSensor{
		{ID: "poll", Name: "Poll", Path: path, ReadIntervalMs: 100},
	}
	w, err := NewFileWatcher(mc, "dev1", configs)
	if err != nil {
		t.Fatalf("NewFileWatcher error: %v", err)
	}
	w.Start()
	defer w.Stop()

	time.Sleep(400 * time.Millisecond)

	expectedTopic := "hassc/dev1/sensor/poll/state"
	pubs := mc.getPublished(expectedTopic)
	if len(pubs) < 2 {
		t.Errorf("expected at least 2 publishes via polling, got %d", len(pubs))
	}
}
