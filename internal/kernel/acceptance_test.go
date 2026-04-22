package kernel

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"agent-memory/internal/auth"
)

func TestV010Acceptance(t *testing.T) {
	pluginKey, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate plugin key: %v", err)
	}
	pluginBin := buildPlugin(t)
	runtimeDir := t.TempDir()
	logPath := filepath.Join(runtimeDir, "events.jsonl")

	manager, err := New(Config{
		RuntimeDir:       runtimeDir,
		PluginPath:       pluginBin,
		PluginID:         "echo",
		TrustedPublicKey: pluginKey.Public,
		DialTimeout:      2 * time.Second,
		CallTimeout:      150 * time.Millisecond,
		HeartbeatEvery:   100 * time.Millisecond,
		EventLogPath:     logPath,
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer manager.Close()

	os.Setenv("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64", auth.Encode(pluginKey.Private))
	defer os.Unsetenv("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64")

	if err := manager.Start(); err != nil {
		t.Fatalf("start manager: %v", err)
	}
	if _, err := manager.Heartbeat(); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	msg, err := manager.Echo("acceptance")
	if err != nil || msg != "acceptance" {
		t.Fatalf("echo failed: msg=%q err=%v", msg, err)
	}
	if err := manager.Sleep(300 * time.Millisecond); err == nil {
		t.Fatal("expected timeout from sleep")
	}

	ctx, cancel := context.WithCancel(context.Background())
	go manager.MonitorLoop(ctx)
	if err := manager.Kill(); err != nil {
		cancel()
		t.Fatalf("kill: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		state := manager.State()
		if state.PID != 0 && state.Healthy {
			cancel()
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	t.Fatal("acceptance restart did not recover plugin")
}
