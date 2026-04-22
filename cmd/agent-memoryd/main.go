package main

import (
	"context"
	"crypto/ed25519"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"agent-memory/internal/adminrpc"
	"agent-memory/internal/auth"
	"agent-memory/internal/kernel"
)

func main() {
	var (
		runtimeDir = flag.String("runtime-dir", filepath.Join(os.TempDir(), "agent-memory"), "runtime directory")
		pluginPath = flag.String("plugin", "", "path to plugin executable")
		pluginID   = flag.String("plugin-id", "echo", "plugin id")
	)
	flag.Parse()

	if *pluginPath == "" {
		log.Fatal("-plugin is required")
	}
	privateB64 := os.Getenv("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64")
	if privateB64 == "" {
		log.Fatal("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64 is required")
	}
	private, err := auth.Decode(privateB64)
	if err != nil {
		log.Fatalf("decode plugin private key: %v", err)
	}
	if len(private) != ed25519.PrivateKeySize {
		log.Fatalf("invalid private key size: %d", len(private))
	}

	manager, err := kernel.New(kernel.Config{
		RuntimeDir:       *runtimeDir,
		PluginPath:       *pluginPath,
		PluginID:         *pluginID,
		TrustedPublicKey: private[32:],
		DialTimeout:      3 * time.Second,
		CallTimeout:      500 * time.Millisecond,
		HeartbeatEvery:   2 * time.Second,
		EventLogPath:     filepath.Join(*runtimeDir, "events.jsonl"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer manager.Close()

	if err := manager.Start(); err != nil {
		log.Fatal(err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go manager.MonitorLoop(ctx)
	if err := adminrpc.Serve(ctx, filepath.Join(*runtimeDir, "admin.sock"), manager); err != nil {
		log.Fatal(err)
	}
}
