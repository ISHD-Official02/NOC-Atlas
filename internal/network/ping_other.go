//go:build !windows

package network

import (
	"context"
	"time"
)

func Ping(ctx context.Context, target string, timeout time.Duration, size int, ttl int, mode IPMode) PingResult {
	r := PingResult{Target: target}
	resolveCtx, cancel := context.WithTimeout(ctx, timeout)
	ip, _, err := ResolveTarget(resolveCtx, target, mode)
	cancel()
	if err != nil {
		r.setResolveError(err)
		return r
	}
	r.IP = ip.String()
	r.StatusText = "UNSUPPORTED"
	r.Error = "ICMP Windows API disponibile solo nella build Windows"
	return r
}
