package main

import (
	"log"
	"net/rpc"
	"os"
	"strconv"
	"time"

	"agent-memory/internal/auth"
	"agent-memory/internal/runtime"
	"agent-memory/internal/testpluginapi"
)

type testPlugin struct {
	pluginID     string
	version      string
	generationID uint64
	startedAt    time.Time
}

func (p *testPlugin) Capabilities(_ testpluginapi.Empty, out *testpluginapi.CapabilitiesResponse) error {
	*out = testpluginapi.CapabilitiesResponse{
		PluginID:     p.pluginID,
		Version:      p.version,
		GenerationID: p.generationID,
		Capabilities: []string{"heartbeat", "echo", "sleep", "crash", "shutdown"},
	}
	return nil
}

func (p *testPlugin) Heartbeat(_ testpluginapi.Empty, out *testpluginapi.HeartbeatResponse) error {
	*out = testpluginapi.HeartbeatResponse{
		PluginID:      p.pluginID,
		Version:       p.version,
		GenerationID:  p.generationID,
		UptimeSeconds: int64(time.Since(p.startedAt).Seconds()),
		Status:        testpluginapi.StatusHealthy,
	}
	return nil
}

func (p *testPlugin) Echo(in testpluginapi.EchoRequest, out *testpluginapi.EchoResponse) error {
	*out = testpluginapi.EchoResponse{Message: in.Message}
	return nil
}

func (p *testPlugin) Sleep(in testpluginapi.SleepRequest, _ *testpluginapi.Empty) error {
	time.Sleep(in.Duration)
	return nil
}

func (p *testPlugin) Crash(in testpluginapi.CrashRequest, _ *testpluginapi.Empty) error {
	os.Exit(in.Code)
	return nil
}

func (p *testPlugin) Shutdown(_ testpluginapi.Empty, _ *testpluginapi.Empty) error {
	go func() {
		if marker := os.Getenv("AGENT_MEMORY_PLUGIN_SHUTDOWN_MARKER"); marker != "" {
			_ = os.WriteFile(marker, []byte("shutdown\n"), 0o600)
		}
		time.Sleep(50 * time.Millisecond)
		os.Exit(0)
	}()
	return nil
}

func main() {
	sock := os.Getenv("AGENT_MEMORY_PLUGIN_SOCKET")
	if sock == "" {
		log.Fatal("AGENT_MEMORY_PLUGIN_SOCKET is required")
	}
	pluginID := os.Getenv("AGENT_MEMORY_PLUGIN_ID")
	if pluginID == "" {
		pluginID = "echo"
	}
	genStr := os.Getenv("AGENT_MEMORY_PLUGIN_GENERATION")
	generationID, err := strconv.ParseUint(genStr, 10, 64)
	if err != nil {
		log.Fatalf("parse generation: %v", err)
	}
	challengeFile := os.Getenv("AGENT_MEMORY_AUTH_CHALLENGE_FILE")
	privateKeyB64 := os.Getenv("AGENT_MEMORY_PLUGIN_PRIVATE_KEY_B64")
	if challengeFile == "" || privateKeyB64 == "" {
		log.Fatal("auth env is required")
	}
	challenge, err := os.ReadFile(challengeFile)
	if err != nil {
		log.Fatalf("read challenge: %v", err)
	}
	privateKey, err := auth.Decode(privateKeyB64)
	if err != nil {
		log.Fatalf("decode private key: %v", err)
	}
	sig := auth.Sign(privateKey, challenge)
	if err := os.WriteFile(challengeFile+".sig", sig, 0o600); err != nil {
		log.Fatalf("write signature: %v", err)
	}

	listener, err := runtime.ListenUnix(sock)
	if err != nil {
		log.Fatalf("listen unix socket: %v", err)
	}
	defer listener.Close()

	server := rpc.NewServer()
	plugin := &testPlugin{pluginID: pluginID, version: "0.1.0", generationID: generationID, startedAt: time.Now()}
	if err := server.RegisterName(testpluginapi.ServiceName, plugin); err != nil {
		log.Fatalf("register rpc service: %v", err)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go server.ServeConn(conn)
	}
}
