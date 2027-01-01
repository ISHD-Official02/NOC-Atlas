//go:build windows

package network

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	iphlpapi        = syscall.NewLazyDLL("iphlpapi.dll")
	procCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	procCreateFile6 = iphlpapi.NewProc("Icmp6CreateFile")
	procCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
	procSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
	procSendEcho6   = iphlpapi.NewProc("Icmp6SendEcho2")
)

type ipOptionInformation struct {
	TTL         byte
	TOS         byte
	Flags       byte
	OptionsSize byte
	OptionsData uintptr
}

type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

// ipv6AddressEx mirrors Windows IPV6_ADDRESS_EX as returned inside
// ICMPV6_ECHO_REPLY. It is not the same as sockaddr_in6: there is no
// address family field in the reply structure. Keeping the two flowinfo
// halves as uint16 preserves the packed Windows layout and prevents the
// IPv6 address from being read two bytes too late, which caused displays
// such as fe::9:0 instead of 2620:fe::9.
type ipv6AddressEx struct {
	Port          uint16
	FlowInfoUpper uint16
	FlowInfoLower uint16
	Addr          [8]uint16
	ScopeID       uint32
}

type icmp6EchoReply struct {
	Address       ipv6AddressEx
	Status        uint32
	RoundTripTime uint32
}

func ipv6AddressExIP(addr ipv6AddressEx) net.IP {
	var b [16]byte
	for i, word := range addr.Addr {
		binary.LittleEndian.PutUint16(b[i*2:], word)
	}
	if b == [16]byte{} {
		return nil
	}
	return net.IP(b[:])
}

func invalidICMPHandle(handle uintptr) bool {
	return handle == 0 || handle == uintptr(^uintptr(0)) || handle == uintptr(^uint32(0))
}

func Ping(ctx context.Context, target string, timeout time.Duration, size int, ttl int, mode IPMode) (result PingResult) {
	result = PingResult{Target: target}
	defer func() {
		if r := recover(); r != nil {
			result.OK = false
			result.Status = StatusGeneralFail
			result.StatusText = "ICMP ERROR"
			result.TimedOut = false
			result.Error = fmt.Sprintf("panic protetta nel motore ping: %v", r)
		}
	}()

	if size < 8 {
		size = 8
	}
	if size > 1400 {
		size = 1400
	}
	if timeout < 50*time.Millisecond {
		timeout = 50 * time.Millisecond
	}

	resolveCtx, cancel := context.WithTimeout(ctx, timeout)
	ip, _, err := ResolveTarget(resolveCtx, target, mode)
	cancel()
	if err != nil {
		result.setResolveError(err)
		return result
	}
	result.IP = ip.String()
	if ip4 := ip.To4(); ip4 != nil {
		return sendICMPEcho4(ctx, target, ip4, timeout, size, ttl)
	}
	return sendICMPEcho6(ctx, target, ip, timeout, size, ttl)
}

func sendICMPEcho4(ctx context.Context, target string, ip net.IP, timeout time.Duration, size int, ttl int) PingResult {
	result := PingResult{Target: target, IP: ip.String(), IPFamily: "IPv4"}
	handle, _, _ := procCreateFile.Call()
	if invalidICMPHandle(handle) {
		result.StatusText = "ICMP ERROR"
		result.Error = "IcmpCreateFile fallito"
		return result
	}
	defer procCloseHandle.Call(handle)

	data := make([]byte, size)
	for i := range data {
		data[i] = byte('A' + (i % 26))
	}
	replySize := uint32(unsafe.Sizeof(icmpEchoReply{})) + uint32(size) + 32
	reply := make([]byte, replySize)

	var options *ipOptionInformation
	if ttl > 0 {
		options = &ipOptionInformation{TTL: byte(ttl)}
	}

	ip4 := ip.To4()
	if ip4 == nil {
		result.StatusText = "ICMP ERROR"
		result.Error = "indirizzo IPv4 non valido per IcmpSendEcho"
		return result
	}
	dest := binary.LittleEndian.Uint32(ip4)

	select {
	case <-ctx.Done():
		result.StatusText = "CANCELLED"
		result.Error = ctx.Err().Error()
		return result
	default:
	}

	// The pointer-to-uintptr conversion must appear inside the Call argument
	// list (unsafe.Pointer rule 4). Storing it in a variable first leaves
	// options on the goroutine stack: if the stack grows before the DLL reads
	// it, Windows receives a stale address and an undefined TTL/Hop Limit.
	// A nil *ipOptionInformation is passed as NULL.
	ret, _, callErr := procSendEcho.Call(
		handle,
		uintptr(dest),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(uint16(len(data))),
		uintptr(unsafe.Pointer(options)),
		uintptr(unsafe.Pointer(&reply[0])),
		uintptr(replySize),
		uintptr(uint32(timeout.Milliseconds())),
	)
	runtime.KeepAlive(options)
	runtime.KeepAlive(data)
	runtime.KeepAlive(reply)
	if ret == 0 {
		result.setSendFailure(callErr, "ICMP ERROR")
		return result
	}
	echo := (*icmpEchoReply)(unsafe.Pointer(&reply[0]))
	result.setReplyStatus(echo.Status, echo.RoundTripTime)
	var addrBytes [4]byte
	binary.LittleEndian.PutUint32(addrBytes[:], echo.Address)
	result.ReplyIP = net.IPv4(addrBytes[0], addrBytes[1], addrBytes[2], addrBytes[3]).String()
	return result
}

func sendICMPEcho6(ctx context.Context, target string, ip net.IP, timeout time.Duration, size int, ttl int) PingResult {
	ip16 := ip.To16()
	if ip16 == nil || ip.To4() != nil {
		return PingResult{Target: target, IP: ip.String(), IPFamily: "IPv6", StatusText: "DNS ERROR", Error: "indirizzo IPv6 non valido"}
	}

	result := PingResult{Target: target, IP: ip.String(), IPFamily: "IPv6"}
	handle, _, _ := procCreateFile6.Call()
	if invalidICMPHandle(handle) {
		result.StatusText = "ICMPV6 ERROR"
		result.Error = "Icmp6CreateFile fallito"
		return result
	}
	defer procCloseHandle.Call(handle)

	data := make([]byte, size)
	for i := range data {
		data[i] = byte('a' + (i % 26))
	}

	// Icmp6SendEcho2 richiede sia SourceAddress sia DestinationAddress come
	// puntatori a sockaddr_in6. La v10.0.49 passava SourceAddress = NULL:
	// su alcune installazioni Windows questo può rendere instabile il motore
	// ICMPv6 invece di restituire semplicemente ERROR_INVALID_PARAMETER.
	source := syscall.RawSockaddrInet6{Family: syscall.AF_INET6}
	dest := syscall.RawSockaddrInet6{Family: syscall.AF_INET6}
	copy(dest.Addr[:], ip16)

	var options *ipOptionInformation
	if ttl > 0 {
		options = &ipOptionInformation{TTL: byte(ttl)}
	}

	replySize := uint32(unsafe.Sizeof(icmp6EchoReply{})) + uint32(size) + 128
	reply := make([]byte, replySize)

	select {
	case <-ctx.Done():
		result.StatusText = "CANCELLED"
		result.Error = ctx.Err().Error()
		return result
	default:
	}

	// The pointer-to-uintptr conversion must appear inside the Call argument
	// list (unsafe.Pointer rule 4). Storing it in a variable first leaves
	// options on the goroutine stack: if the stack grows before the DLL reads
	// it, Windows receives a stale address and an undefined TTL/Hop Limit.
	// A nil *ipOptionInformation is passed as NULL.
	ret, _, callErr := procSendEcho6.Call(
		handle,
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&source)),
		uintptr(unsafe.Pointer(&dest)),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(uint16(len(data))),
		uintptr(unsafe.Pointer(options)),
		uintptr(unsafe.Pointer(&reply[0])),
		uintptr(replySize),
		uintptr(uint32(timeout.Milliseconds())),
	)
	runtime.KeepAlive(options)
	runtime.KeepAlive(data)
	runtime.KeepAlive(reply)
	if ret == 0 {
		result.setSendFailure(callErr, "ICMPV6 ERROR")
		return result
	}

	echo := (*icmp6EchoReply)(unsafe.Pointer(&reply[0]))
	result.setReplyStatus(echo.Status, echo.RoundTripTime)
	if replyIP := ipv6AddressExIP(echo.Address); replyIP != nil {
		result.ReplyIP = replyIP.String()
	}
	return result
}
