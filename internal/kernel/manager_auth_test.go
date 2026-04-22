package kernel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"agent-memory/internal/auth"
)

func TestVerifyPluginSignatureAllowsUnsignedWhenNoTrustedKey(t *testing.T) {
	manager, err := New(Config{
		RuntimeDir:   t.TempDir(),
		PluginPath:   buildPlugin(t),
		PluginID:     "echo",
		DialTimeout:  50 * time.Millisecond,
		EventLogPath: filepath.Join(t.TempDir(), "events.jsonl"),
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer manager.Close()

	if err := manager.verifyPluginSignature(filepath.Join(t.TempDir(), "echo.auth"), []byte("challenge")); err != nil {
		t.Fatalf("verify plugin signature: %v", err)
	}
}

func TestVerifyPluginSignatureAcceptsTrustedSignature(t *testing.T) {
	key, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate keypair: %v", err)
	}
	runtimeDir := t.TempDir()
	manager, err := New(Config{
		RuntimeDir:       runtimeDir,
		PluginPath:       buildPlugin(t),
		PluginID:         "echo",
		TrustedPublicKey: key.Public,
		DialTimeout:      100 * time.Millisecond,
		EventLogPath:     filepath.Join(runtimeDir, "events.jsonl"),
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer manager.Close()

	authPath := filepath.Join(runtimeDir, "echo.auth")
	challenge := []byte("challenge")
	sig := auth.Sign(key.Private, challenge)
	if err := os.WriteFile(authPath+".sig", sig, 0o600); err != nil {
		t.Fatalf("write signature: %v", err)
	}

	if err := manager.verifyPluginSignature(authPath, challenge); err != nil {
		t.Fatalf("verify plugin signature: %v", err)
	}
}

func TestVerifyPluginSignatureRejectsBadSignature(t *testing.T) {
	trusted, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate trusted keypair: %v", err)
	}
	actual, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate actual keypair: %v", err)
	}
	runtimeDir := t.TempDir()
	manager, err := New(Config{
		RuntimeDir:       runtimeDir,
		PluginPath:       buildPlugin(t),
		PluginID:         "echo",
		TrustedPublicKey: trusted.Public,
		DialTimeout:      100 * time.Millisecond,
		EventLogPath:     filepath.Join(runtimeDir, "events.jsonl"),
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer manager.Close()

	authPath := filepath.Join(runtimeDir, "echo.auth")
	challenge := []byte("challenge")
	sig := auth.Sign(actual.Private, challenge)
	if err := os.WriteFile(authPath+".sig", sig, 0o600); err != nil {
		t.Fatalf("write signature: %v", err)
	}

	err = manager.verifyPluginSignature(authPath, challenge)
	if err == nil || !strings.Contains(err.Error(), "verification failed") {
		t.Fatalf("verify plugin signature error = %v, want verification failure", err)
	}
}

func TestVerifyPluginSignatureTimesOutWhenSignatureMissing(t *testing.T) {
	key, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatalf("generate keypair: %v", err)
	}
	runtimeDir := t.TempDir()
	manager, err := New(Config{
		RuntimeDir:       runtimeDir,
		PluginPath:       buildPlugin(t),
		PluginID:         "echo",
		TrustedPublicKey: key.Public,
		DialTimeout:      50 * time.Millisecond,
		EventLogPath:     filepath.Join(runtimeDir, "events.jsonl"),
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer manager.Close()

	err = manager.verifyPluginSignature(filepath.Join(runtimeDir, "echo.auth"), []byte("challenge"))
	if err == nil || !strings.Contains(err.Error(), "signature timeout") {
		t.Fatalf("verify plugin signature error = %v, want timeout", err)
	}
}
