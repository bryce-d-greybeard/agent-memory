package kernel

import (
	"context"
	"time"

	"agent-memory/internal/eventlog"
	"agent-memory/internal/testpluginapi"
)

// MonitorLoop polls plugin heartbeat until the context is canceled.
// When a heartbeat fails, it records the failure and attempts a restart.
func (m *Manager) MonitorLoop(ctx context.Context) {
	ticker := time.NewTicker(m.cfg.HeartbeatEvery)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hb, err := m.Heartbeat()
			if err != nil {
				select {
				case <-m.closedCh:
					return
				default:
				}
				_ = m.log.Write(eventlog.Event{Type: "heartbeat_failed", Plugin: m.cfg.PluginID, Message: err.Error()})
				_ = m.Restart()
				continue
			}
			if hb.Status == testpluginapi.StatusUnhealthy {
				_ = m.log.Write(eventlog.Event{Type: "heartbeat_unhealthy", Plugin: m.cfg.PluginID, Message: string(hb.Status)})
				_ = m.Restart()
			}
		}
	}
}
