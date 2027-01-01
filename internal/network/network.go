package network

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	StatusSuccess     uint32 = 0
	StatusTimedOut    uint32 = 11010
	StatusTTLExpired  uint32 = 11013
	StatusHostUnreach uint32 = 11003
	StatusNetUnreach  uint32 = 11002
	StatusGeneralFail uint32 = 11050
)

type PingResult struct {
	Target     string        `json:"target"`
	IP         string        `json:"ip"`
	IPFamily   string        `json:"ipFamily"`
	ReplyIP    string        `json:"replyIp"`
	RTT        time.Duration `json:"rtt"`
	RTTMs      int64         `json:"rttMs"`
	RTTMsExact float64       `json:"rttMsExact,omitempty"`
	RTTSource  string        `json:"rttSource,omitempty"`
	Status     uint32        `json:"statusCode"`
	StatusText string        `json:"status"`
	OK         bool          `json:"ok"`
	TTLExpired bool          `json:"ttlExpired"`
	TimedOut   bool          `json:"timedOut"`
	// RemoteError: an ICMP error (not an Echo Reply) answered the probe.
	RemoteError bool   `json:"remoteError,omitempty"`
	Error       string `json:"error,omitempty"`
}

type IPMode string

type dnsCacheEntry struct {
	IP        net.IP
	Canonical string
	Err       string
	ExpiresAt time.Time
}

type dnsInflightCall struct {
	done      chan struct{}
	ip        net.IP
	canonical string
	err       error
}

var dnsCache = struct {
	sync.Mutex
	m        map[string]dnsCacheEntry
	inflight map[string]*dnsInflightCall
}{m: map[string]dnsCacheEntry{}, inflight: map[string]*dnsInflightCall{}}

const (
	dnsPositiveTTL = 5 * time.Minute
	dnsNegativeTTL = 30 * time.Second
	// A transient resolver failure must not hide the target for 30 s.
	dnsTransientTTL  = 5 * time.Second
	dnsLookupTimeout = 6 * time.Second
)

const (
	ModeAuto IPMode = "auto"
	ModeIPv4 IPMode = "ipv4"
	ModeIPv6 IPMode = "ipv6"
)

func DNSStats() (cacheSize int, inflight int) {
	dnsCache.Lock()
	defer dnsCache.Unlock()
	now := time.Now()
	for k, ent := range dnsCache.m {
		if now.After(ent.ExpiresAt) {
			delete(dnsCache.m, k)
		}
	}
	return len(dnsCache.m), len(dnsCache.inflight)
}

func ResolveTarget(ctx context.Context, target string, mode IPMode) (net.IP, string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, "", errors.New("target vuoto")
	}
	if ip := net.ParseIP(target); ip != nil {
		switch mode {
		case ModeIPv4:
			if ip.To4() == nil {
				return nil, "", errors.New("il target non è IPv4")
			}
			return ip.To4(), target, nil
		case ModeIPv6:
			if ip.To4() != nil || ip.To16() == nil {
				return nil, "", errors.New("il target non è IPv6")
			}
			return ip, target, nil
		default:
			if ip.To4() != nil {
				return ip.To4(), target, nil
			}
			return ip, target, nil
		}
	}

	key := strings.ToLower(target) + "|" + string(mode)
	now := time.Now()
	dnsCache.Lock()
	for k, ent := range dnsCache.m {
		if now.After(ent.ExpiresAt) {
			delete(dnsCache.m, k)
		}
	}
	if ent, ok := dnsCache.m[key]; ok && now.Before(ent.ExpiresAt) {
		dnsCache.Unlock()
		if ent.Err != "" {
			return nil, target, errors.New(ent.Err)
		}
		return append(net.IP(nil), ent.IP...), ent.Canonical, nil
	}
	if call, ok := dnsCache.inflight[key]; ok {
		dnsCache.Unlock()
		return waitDNSCall(ctx, target, call)
	}
	call := &dnsInflightCall{done: make(chan struct{})}
	dnsCache.inflight[key] = call
	dnsCache.Unlock()
	// The lookup is shared by every caller waiting for this name, so it must not
	// inherit the deadline or the cancellation of whoever arrived first.
	go runSharedLookup(key, target, mode, call)
	return waitDNSCall(ctx, target, call)
}

func waitDNSCall(ctx context.Context, target string, call *dnsInflightCall) (net.IP, string, error) {
	select {
	case <-call.done:
		if call.err != nil {
			return nil, target, call.err
		}
		return append(net.IP(nil), call.ip...), call.canonical, nil
	case <-ctx.Done():
		return nil, target, ctx.Err()
	}
}

// lookupIPAddr is replaceable by deterministic tests.
var lookupIPAddr = func(ctx context.Context, host string) ([]net.IPAddr, error) {
	return (&net.Resolver{}).LookupIPAddr(ctx, host)
}

func runSharedLookup(key, target string, mode IPMode, call *dnsInflightCall) {
	ctx, cancel := context.WithTimeout(context.Background(), dnsLookupTimeout)
	defer cancel()
	call.err = errors.New("risoluzione DNS interrotta")
	entry := dnsCacheEntry{}
	defer func() {
		dnsCache.Lock()
		if entry.ExpiresAt.After(time.Now()) {
			dnsCache.m[key] = entry
		}
		delete(dnsCache.inflight, key)
		dnsCache.Unlock()
		close(call.done)
	}()
	ips, err := lookupIPAddr(ctx, target)
	if err != nil {
		call.err = err
		// Only an authoritative "not found" deserves the full negative TTL. A
		// resolver timeout or a temporary failure is retried shortly.
		ttl := dnsTransientTTL
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			ttl = dnsNegativeTTL
		}
		entry = dnsCacheEntry{Err: err.Error(), ExpiresAt: time.Now().Add(ttl)}
		return
	}
	selected := selectAddress(ips, mode)
	if selected == nil {
		call.err = errors.New("nessun indirizzo compatibile trovato")
		entry = dnsCacheEntry{Err: call.err.Error(), ExpiresAt: time.Now().Add(dnsNegativeTTL)}
		return
	}
	call.err = nil
	call.ip = selected
	call.canonical = target
	entry = dnsCacheEntry{IP: append(net.IP(nil), selected...), Canonical: target, ExpiresAt: time.Now().Add(dnsPositiveTTL)}
}

func selectAddress(ips []net.IPAddr, mode IPMode) net.IP {
	for _, addr := range ips {
		ip := addr.IP
		if (mode == ModeIPv4 || mode == ModeAuto) && ip.To4() != nil {
			return append(net.IP(nil), ip.To4()...)
		}
		if mode == ModeIPv6 && ip.To4() == nil && ip.To16() != nil {
			return append(net.IP(nil), ip...)
		}
	}
	if mode == ModeAuto {
		for _, addr := range ips {
			if addr.IP.To16() != nil {
				return append(net.IP(nil), addr.IP...)
			}
		}
	}
	return nil
}

// setResolveError keeps a cancelled probe distinct from a DNS failure.
func (r *PingResult) setResolveError(err error) {
	r.StatusText = "DNS ERROR"
	if errors.Is(err, context.Canceled) {
		r.StatusText = "CANCELLED"
	}
	r.Error = err.Error()
	if errors.Is(err, context.DeadlineExceeded) {
		r.Error = "risoluzione DNS non completata entro il timeout della sonda"
	}
}

type ResolvedAddress struct {
	IP     string `json:"ip"`
	Family string `json:"family"`
}

type ResolveResult struct {
	Host      string            `json:"host"`
	Mode      string            `json:"mode"`
	Selected  string            `json:"selected"`
	Family    string            `json:"family"`
	Addresses []ResolvedAddress `json:"addresses"`
	Error     string            `json:"error,omitempty"`
}

func ResolveInfo(ctx context.Context, target string, mode IPMode) ResolveResult {
	res := ResolveResult{Host: target, Mode: string(mode)}
	if strings.TrimSpace(target) == "" {
		res.Error = "target vuoto"
		return res
	}
	if ip := net.ParseIP(target); ip != nil {
		fam := "IPv6"
		if ip.To4() != nil {
			fam = "IPv4"
		}
		res.Addresses = append(res.Addresses, ResolvedAddress{IP: ip.String(), Family: fam})
		res.Selected = ip.String()
		res.Family = fam
		return res
	}
	ips, err := (&net.Resolver{}).LookupIPAddr(ctx, target)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	for _, a := range ips {
		fam := "IPv6"
		if a.IP.To4() != nil {
			fam = "IPv4"
		}
		res.Addresses = append(res.Addresses, ResolvedAddress{IP: a.IP.String(), Family: fam})
	}
	ip, _, err := ResolveTarget(ctx, target, mode)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Selected = ip.String()
	if ip.To4() != nil {
		res.Family = "IPv4"
	} else {
		res.Family = "IPv6"
	}
	return res
}

func IPCapabilities() map[string]any {
	return map[string]any{"ipv4Ping": true, "ipv6Ping": true, "ipv4Traceroute": true, "ipv6Traceroute": true, "engine": EngineName(), "note": "IPv4 e IPv6 ICMP disponibili per monitoraggio latenze e WinMTR hop-by-hop su Windows."}
}

func EngineName() string {
	return "Windows ICMP API IPv4/IPv6"
}
