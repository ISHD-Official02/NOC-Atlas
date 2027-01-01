package network

import (
	"fmt"
	"syscall"
)

// IP_STATUS values from ipexport.h. They are ICMP outcomes, not Win32 or
// Winsock errors: FormatMessage(11010) returns an unrelated QoS text ("lack of
// resources"), so these codes must never be described through syscall.Errno.
const (
	statusBufTooSmall      uint32 = 11001
	statusProtUnreach      uint32 = 11004 // ICMPv6: administratively prohibited
	statusPortUnreach      uint32 = 11005
	statusNoResources      uint32 = 11006
	statusBadOption        uint32 = 11007
	statusHWError          uint32 = 11008
	statusPacketTooBig     uint32 = 11009
	statusBadReq           uint32 = 11011
	statusBadRoute         uint32 = 11012
	statusReassemblyTime   uint32 = 11014
	statusParamProblem     uint32 = 11015
	statusSourceQuench     uint32 = 11016
	statusOptionTooBig     uint32 = 11017
	statusBadDestination   uint32 = 11018
	statusDestUnreach      uint32 = 11040
	statusTimeExceeded     uint32 = 11041
	statusBadHeader        uint32 = 11042
	statusUnrecognizedNext uint32 = 11043
	statusICMPError        uint32 = 11044
	statusScopeMismatch    uint32 = 11045
)

type icmpStatusInfo struct {
	text   string
	detail string
	// remote: the status describes an ICMP error answering a probe that left
	// this host. It is neither an Echo Reply nor a local API failure.
	remote bool
}

var icmpStatuses = map[uint32]icmpStatusInfo{
	StatusSuccess:          {"OK", "", false},
	StatusTimedOut:         {"TIMEOUT", "IP_REQ_TIMED_OUT: nessuna risposta ICMP entro il timeout", false},
	StatusTTLExpired:       {"TTL EXPIRED", "IP_TTL_EXPIRED_TRANSIT: TTL/Hop Limit esaurito in transito", false},
	StatusHostUnreach:      {"HOST UNREACHABLE", "IP_DEST_HOST_UNREACHABLE: host di destinazione non raggiungibile", true},
	StatusNetUnreach:       {"NET UNREACHABLE", "IP_DEST_NET_UNREACHABLE: rete di destinazione non raggiungibile", true},
	statusProtUnreach:      {"PROHIBITED/PROTOCOL UNREACHABLE", "IP_DEST_PROT_UNREACHABLE / IP_DEST_PROHIBITED: bloccato o protocollo non raggiungibile", true},
	statusPortUnreach:      {"PORT UNREACHABLE", "IP_DEST_PORT_UNREACHABLE: porta non raggiungibile", true},
	statusPacketTooBig:     {"PACKET TOO BIG", "IP_PACKET_TOO_BIG: pacchetto oltre la MTU del percorso", true},
	statusBadRoute:         {"BAD ROUTE", "IP_BAD_ROUTE: percorso non valido", true},
	statusReassemblyTime:   {"REASSEMBLY EXPIRED", "IP_TTL_EXPIRED_REASSEM: tempo di riassemblaggio esaurito", true},
	statusParamProblem:     {"PARAMETER PROBLEM", "IP_PARAM_PROBLEM: intestazione rifiutata da un nodo", true},
	statusSourceQuench:     {"SOURCE QUENCH", "IP_SOURCE_QUENCH: nodo congestionato", true},
	statusDestUnreach:      {"DESTINATION UNREACHABLE", "IP_DEST_UNREACHABLE: destinazione non raggiungibile", true},
	statusTimeExceeded:     {"TIME EXCEEDED", "IP_TIME_EXCEEDED: tempo esaurito in transito", true},
	statusBadHeader:        {"BAD HEADER", "IP_BAD_HEADER: intestazione IPv6 rifiutata", true},
	statusUnrecognizedNext: {"UNRECOGNIZED NEXT HEADER", "IP_UNRECOGNIZED_NEXT_HEADER: intestazione successiva non riconosciuta", true},
	statusICMPError:        {"REMOTE ICMP ERROR", "IP_ICMP_ERROR: errore ICMP segnalato da un nodo", true},
	statusScopeMismatch:    {"SCOPE MISMATCH", "IP_DEST_SCOPE_MISMATCH: ambito IPv6 non compatibile", true},
	// Local stack/API conditions: no evidence that a packet left this host.
	statusBufTooSmall:    {"ICMP ERROR", "IP_BUF_TOO_SMALL: buffer di risposta insufficiente", false},
	statusNoResources:    {"ICMP ERROR", "IP_NO_RESOURCES: risorse locali insufficienti", false},
	statusBadOption:      {"ICMP ERROR", "IP_BAD_OPTION: opzione IP non valida", false},
	statusHWError:        {"ICMP ERROR", "IP_HW_ERROR: errore hardware locale", false},
	statusBadReq:         {"ICMP ERROR", "IP_BAD_REQ: richiesta non valida", false},
	statusOptionTooBig:   {"ICMP ERROR", "IP_OPTION_TOO_BIG: opzione IP troppo grande", false},
	statusBadDestination: {"ICMP ERROR", "IP_BAD_DESTINATION: destinazione non valida", false},
	StatusGeneralFail:    {"ICMP ERROR", "IP_GENERAL_FAILURE: errore generale dello stack locale", false},
}

// StatusMessage returns the short label shown in the dashboard.
func StatusMessage(code uint32) string {
	if info, ok := icmpStatuses[code]; ok {
		return info.text
	}
	return "ICMP STATUS"
}

// IsRemoteICMPError reports whether a status carried by a reply structure is an
// ICMP error sent back for the probe.
func IsRemoteICMPError(code uint32) bool { return icmpStatuses[code].remote }

func icmpStatusDetail(code uint32) string {
	if info, ok := icmpStatuses[code]; ok && info.detail != "" {
		return fmt.Sprintf("%s (%d)", info.detail, code)
	}
	return fmt.Sprintf("IP_STATUS %d", code)
}

func isIPStatusCode(code uint32) bool { return code >= 11000 && code <= StatusGeneralFail }

// setReplyStatus records the status found in ICMP_ECHO_REPLY/ICMPV6_ECHO_REPLY.
func (r *PingResult) setReplyStatus(status, milliseconds uint32) {
	r.setWindowsRTT(status, milliseconds)
	r.RemoteError = IsRemoteICMPError(status)
	if !r.OK && !r.TTLExpired {
		r.Error = icmpStatusDetail(status)
	}
}

// setSendFailure classifies IcmpSendEcho/Icmp6SendEcho2 returning zero. Only
// IP_REQ_TIMED_OUT proves that Windows waited for a reply; every other value is
// a local failure and must not become packet loss.
func (r *PingResult) setSendFailure(callErr error, localLabel string) {
	code := uint32(0)
	if errno, ok := callErr.(syscall.Errno); ok {
		code = uint32(errno)
	}
	if code == StatusTimedOut {
		r.Status, r.StatusText, r.TimedOut = StatusTimedOut, StatusMessage(StatusTimedOut), true
		r.Error = icmpStatusDetail(StatusTimedOut)
		return
	}
	r.Status, r.StatusText = code, localLabel
	switch {
	case code == 0:
		r.Status = StatusGeneralFail
		r.Error = "API ICMP: nessuna risposta e nessun codice di errore"
	case isIPStatusCode(code):
		r.Error = icmpStatusDetail(code)
	default:
		r.Error = fmt.Sprintf("errore Win32 %d: %s", code, callErr.Error())
	}
}
