package sensor

import (
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/ChrisOboe/hassc/internal/config"
	"github.com/ChrisOboe/hassc/internal/discovery"
	"github.com/ChrisOboe/hassc/internal/mqtt"
	"github.com/fsnotify/fsnotify"
)

type FileWatcher struct {
	configs       []config.FileSensor
	client        mqtt.PublisherSubscriber
	uniqID        string
	watcher       *fsnotify.Watcher
	quit          chan struct{}
	retryInterval time.Duration
}

const defaultRetryInterval = 5 * time.Second

func NewFileWatcher(client mqtt.PublisherSubscriber, uniqID string, configs []config.FileSensor) (*FileWatcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &FileWatcher{
		configs:       configs,
		client:        client,
		uniqID:        uniqID,
		watcher:       w,
		quit:          make(chan struct{}),
		retryInterval: defaultRetryInterval,
	}, nil
}

func (w *FileWatcher) Start() {
	go w.loop()
}

func (w *FileWatcher) Stop() {
	close(w.quit)
	_ = w.watcher.Close()
}

func (w *FileWatcher) loop() {
	backoff := make(map[string]time.Duration)
	for _, s := range w.configs {
		if err := w.addWatch(s.Path); err != nil {
			slog.Warn("file not found at startup, will retry", "sensor", s.ID, "path", s.Path, "error", err)
			backoff[s.ID] = time.Second
		} else {
			slog.Info("watching file", "sensor", s.ID, "path", s.Path)
			w.readAndPublish(s)
		}
		if s.ReadIntervalMs > 0 {
			go w.pollLoop(s)
		}
	}

	retryTicker := time.NewTicker(w.retryInterval)
	defer retryTicker.Stop()

	for {
		select {
		case <-w.quit:
			return
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
				for _, s := range w.configs {
					if event.Name == s.Path {
						w.readAndPublish(s)
						break
					}
				}
			}
			if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
				for _, s := range w.configs {
					if event.Name == s.Path {
						slog.Warn("file removed, will retry watch", "sensor", s.ID, "path", s.Path)
						backoff[s.ID] = time.Second
						break
					}
				}
			}
		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			slog.Error("fsnotify error", "error", err)
		case <-retryTicker.C:
			for _, s := range w.configs {
				if d, ok := backoff[s.ID]; ok {
					backoff[s.ID] = min(d*2, 5*time.Minute)
					if err := w.addWatch(s.Path); err == nil {
						slog.Info("file re-appeared, watching", "sensor", s.ID, "path", s.Path)
						delete(backoff, s.ID)
						w.readAndPublish(s)
					} else {
						slog.Debug("file still missing", "sensor", s.ID, "path", s.Path, "next_retry", backoff[s.ID])
					}
				}
			}
		}
	}
}

func (w *FileWatcher) pollLoop(s config.FileSensor) {
	interval := time.Duration(s.ReadIntervalMs) * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-w.quit:
			return
		case <-ticker.C:
			w.readAndPublish(s)
		}
	}
}

func (w *FileWatcher) addWatch(path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return w.watcher.Add(path)
}

func (w *FileWatcher) readAndPublish(s config.FileSensor) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		slog.Warn("failed to read file", "sensor", s.ID, "path", s.Path, "error", err)
		return
	}

	content := string(data)

	lines := strings.Split(strings.TrimSpace(content), "\n")
	lastLine := ""
	if len(lines) > 0 {
		lastLine = lines[len(lines)-1]
	}

	topic := discovery.SensorStateTopic(w.uniqID, s.ID)
	if err := w.client.Publish(topic, 1, true, []byte(lastLine)); err != nil {
		slog.Warn("failed to publish file content", "sensor", s.ID, "error", err)
	}
}
