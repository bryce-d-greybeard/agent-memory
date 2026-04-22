package kernel

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"agent-memory/internal/auth"
)

var (
	failurePluginBuildPath string
	failurePluginBuildErr  error
)

func buildFailurePlugin(t *testing.T) string {
	t.Helper()
	pluginBuildOnce.Do(func() {})
	if failurePluginBuildPath != "" || failurePluginBuildErr != nil {
		if failurePluginBuildErr != nil {
			t.Fatal(failurePluginBuildErr)
		}
		return failurePluginBuildPath
	}
	cacheDir, err := os.MkdirTemp("", "agent-memory-kernel-failure-test-")
	if err != nil {
		failurePluginBuildErr = fmt.Errorf("make failure plugin cache dir: %w", err)
		t.Fatal(failurePluginBuildErr)
	}
	failurePluginBuildPath = filepath.Join(cacheDir, "agent-memory-plugin-failure")
	cmd := exec.Command("go", "build", "-o", failurePluginBuildPath, "./cmd/agent-memory-plugin-failure")
	cmd.Dir = filepath.Clean(filepath.Join("..", ".."))
	out, err := cmd.CombinedOutput()
	if err != nil {
		failurePluginBuildErr = fmt.Errorf("build failure plugin: %w\n%s", err, string(out))
		t.Fatal(failurePluginBuildErr)
	}
	return failurePluginBuildPath
}

func TestFailurePluginSuite(t *testing.T) {
	tests := []struct {
		name     string
		plugin   string
		pluginID string
		env      map[string]string
		run      func(t *testing.T, m *Manager)
	}{
		{name: "happy-path", plugin: buildPlugin(t), pluginID: "echo", run: expectHealthyEcho},
		{name: "auth-failure", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_SKIP_AUTH_SIGNATURE": "true"}, run: expectStartFailure},
		{name: "identity-mismatch", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_ID": "not-failure"}, run: expectStartFailure},
		{name: "generation-mismatch", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_GENERATION_OFFSET": "1"}, run: expectStartFailure},
		{name: "capabilities-error", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_CAPABILITIES_MODE": "error"}, run: expectStartFailure},
		{name: "capabilities-empty", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_CAPABILITIES_MODE": "empty"}, run: expectStartFailure},
		{name: "heartbeat-unhealthy", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_HEARTBEAT_STATUS": "unhealthy"}, run: expectStartFailure},
		{name: "heartbeat-error", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_HEARTBEAT_ERRORS": "1"}, run: expectStartFailure},
		{name: "timeout", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_SLEEP_SCALE": "2"}, run: expectSleepTimeout},
		{name: "mid-call-crash", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_CRASH_ON_ECHO": "true"}, run: expectEchoFailure},
		{name: "shutdown-delay", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_SHUTDOWN_DELAY_MS": "500"}, run: expectKillWorks},
		{name: "transport-close-on-echo", plugin: buildFailurePlugin(t), pluginID: "failure", env: map[string]string{"AGENT_MEMORY_PLUGIN_BEHAVIOR_CLOSE_ON_ECHO": "true"}, run: expectEchoSuccess},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pluginKey, err := auth.GenerateKeyPair()
			if err != nil {
				t.Fatalf("generate plugin key: %v", err)
			}
			runtimeDir := t.TempDir()
			logPath := filepath.Join(runtimeDir, "events.jsonl")
			manager, err := New(Config{
				RuntimeDir:       runtimeDir,
				PluginPath:       tc.plugin,
				PluginID:         tc.pluginID,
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

			oldEnv := setEnvMap(t, tc.env)
			os.Setenv("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64", auth.Encode(pluginKey.Private))
			defer restoreEnvMap(oldEnv)
			defer os.Unsetenv("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64")

			tc.run(t, manager)
		})
	}
}

func setEnvMap(t *testing.T, env map[string]string) map[string]*string {
	t.Helper()
	old := map[string]*string{}
	for key, value := range env {
		if prior, ok := os.LookupEnv(key); ok {
			copy := prior
			old[key] = &copy
		} else {
			old[key] = nil
		}
		if err := os.Setenv(key, value); err != nil {
			t.Fatalf("setenv %s: %v", key, err)
		}
	}
	return old
}

func restoreEnvMap(old map[string]*string) {
	for key, value := range old {
		if value == nil {
			_ = os.Unsetenv(key)
		} else {
			_ = os.Setenv(key, *value)
		}
	}
}

func expectHealthyEcho(t *testing.T, m *Manager) {
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if got, err := m.Echo("ok"); err != nil || got != "ok" {
		t.Fatalf("echo failed: got=%q err=%v", got, err)
	}
}

func expectStartFailure(t *testing.T, m *Manager) {
	if err := m.Start(); err == nil {
		t.Fatal("expected start failure")
	}
}

func expectUnhealthyHeartbeat(t *testing.T, m *Manager) {
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	hb, err := m.Heartbeat()
	if err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	if hb.Status != "unhealthy" {
		t.Fatalf("heartbeat status=%s want unhealthy", hb.Status)
	}
	if m.State().Healthy {
		t.Fatal("manager should mark plugin unhealthy")
	}
}

func expectSleepTimeout(t *testing.T, m *Manager) {
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := m.Sleep(100 * time.Millisecond); err == nil {
		t.Fatal("expected sleep timeout")
	}
}

func expectEchoFailure(t *testing.T, m *Manager) {
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := m.Echo("boom"); err == nil {
		t.Fatal("expected echo failure")
	}
}

func expectKillWorks(t *testing.T, m *Manager) {
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := m.Kill(); err != nil {
		t.Fatalf("kill: %v", err)
	}
}

func expectEchoSuccess(t *testing.T, m *Manager) {
	if err := m.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := m.Echo("close"); err == nil {
		t.Fatal("expected transport break on echo")
	}
	if m.State().Healthy {
		t.Fatal("manager should mark plugin unhealthy after transport break")
	}
}
