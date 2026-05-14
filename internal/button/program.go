package button

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/ChrisOboe/hassc/internal/config"
	"github.com/ChrisOboe/hassc/internal/discovery"
	"github.com/ChrisOboe/hassc/internal/mqtt"
)

type ProgramRunner struct {
	configs []config.ButtonConfig
	client  mqtt.PublisherSubscriber
	uniqID  string
	active  map[string]context.CancelFunc
	mu      sync.Mutex
}

func NewProgramRunner(client mqtt.PublisherSubscriber, uniqID string, configs []config.ButtonConfig) *ProgramRunner {
	return &ProgramRunner{
		configs: configs,
		client:  client,
		uniqID:  uniqID,
		active:  make(map[string]context.CancelFunc),
	}
}

func (r *ProgramRunner) Start() error {
	for i := range r.configs {
		btn := r.configs[i]
		topic := discovery.ButtonCommandTopic(r.uniqID, btn.ID)
		if err := r.client.Subscribe(topic, 1, func(_ string, payload []byte) {
			if string(payload) == "PRESS" {
				go r.execute(btn)
			}
		}); err != nil {
			return err
		}
		slog.Info("button subscribed", "id", btn.ID, "topic", topic)
	}
	return nil
}

func (r *ProgramRunner) execute(btn config.ButtonConfig) {
	r.mu.Lock()
	if _, exists := r.active[btn.ID]; exists {
		r.mu.Unlock()
		slog.Warn("button already running", "id", btn.ID)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(btn.TimeoutMs)*time.Millisecond)
	r.active[btn.ID] = cancel
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.active, btn.ID)
		r.mu.Unlock()
		cancel()
	}()

	slog.Info("executing button", "id", btn.ID, "program", btn.Program, "args", btn.Args)

	cmd := exec.CommandContext(ctx, btn.Program, btn.Args...)
	output, err := cmd.CombinedOutput()
	outStr := strings.TrimSpace(string(output))

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
		slog.Warn("button failed", "id", btn.ID, "exit_code", exitCode, "output", outStr, "error", err)
	} else {
		slog.Info("button succeeded", "id", btn.ID, "exit_code", exitCode, "output", outStr)
	}

	exitCodeTopic := discovery.SensorStateTopic(r.uniqID, btn.ID+"_exit_code")
	_ = r.client.Publish(exitCodeTopic, 1, true, []byte(fmt.Sprintf("%d", exitCode)))

	lines := strings.Split(outStr, "\n")
	for _, line := range lines {
		if line != "" {
			_ = r.client.Publish(discovery.SensorStateTopic(r.uniqID, btn.ID), 1, false, []byte(line))
		}
	}
}
