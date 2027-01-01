package core

import (
	"context"
	"time"

	"nocmaterialpro.local/suite/internal/network"
)

// pingProbe is a seam: tests replace it with deterministic oracles.
var pingProbe = network.Ping

const suspensionGrace = 10 * time.Second

func runProbe(ctx context.Context, host string, timeout time.Duration, size, ttl int, mode network.IPMode) network.PingResult {
	started := time.Now()
	res := pingProbe(ctx, host, timeout, size, ttl, mode)
	return discardSuspendedTimeout(res, started, time.Now(), timeout)
}

// discardSuspendedTimeout separates a real timeout from one produced by sleep
// or hibernation while the probe was pending. The monotonic clock stops during
// suspension on Windows, therefore the wall clock is compared.
func discardSuspendedTimeout(res network.PingResult, started, ended time.Time, timeout time.Duration) network.PingResult {
	if !res.TimedOut || ended.Round(0).Sub(started.Round(0)) <= timeout+suspensionGrace {
		return res
	}
	res.TimedOut = false
	res.StatusText = "CANCELLED"
	res.Error = "sonda interrotta dalla sospensione del PC: nessun campione"
	return res
}
