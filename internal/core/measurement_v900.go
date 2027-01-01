package core

import (
	"fmt"
	"strings"
)

type RawPacketLoss struct {
	Available bool    `json:"available"`
	Sent      uint64  `json:"sent"`
	Received  uint64  `json:"received"`
	Lost      uint64  `json:"lost"`
	Percent   float64 `json:"percent"`
}

func rawPacketLoss(sent, received uint64) RawPacketLoss {
	out := RawPacketLoss{Sent: sent, Received: received}
	if sent == 0 {
		return out
	}
	out.Available = true
	out.Lost = rawLostPackets(sent, received)
	out.Percent = rawLossPercent(sent, received)
	return out
}

func rawPacketLossFromHistoryPoint(p HistoryPoint) (sent, received uint64) {
	if historyPointICMPSent(p) {
		sent = 1
	}
	if historyPointICMPReceived(p) {
		received = 1
	}
	return sent, received
}

func classifyPacketLoss(m MonitorSnapshot) (classification, conclusion string) {
	loss := rawPacketLoss(m.Sent, m.Received)
	if !loss.Available {
		if m.DNSErrorCount > 0 {
			return "DNS_ERROR_ONLY", "DNS error: nessun pacchetto ICMP utile inviato, packet loss RAW non verificabile"
		}
		if m.BackpressureSkipCount > 0 || m.SchedulerSkipCount > 0 || m.NoSampleCount > 0 || m.ExpiredBeforeSendCount > 0 {
			return "NOT_SENT", "test non inviati/saltati: non sono packet loss ICMP RAW"
		}
		return "NOT_VERIFIED", "nessun ICMP RAW inviato: packet loss N/D"
	}
	if loss.Lost == 0 {
		return "NO_LOSS", "nessuna perdita ICMP RAW rilevata"
	}
	if m.PossibleSelfInducedLoss || strings.EqualFold(m.MeasurementConfidence, "Bassa") {
		return "SUSPICIOUS_LOCAL", "packet loss sospetta: verificare carico locale/scheduler/backpressure"
	}
	if strings.EqualFold(m.MeasurementConfidence, "Alta") {
		return "CONFIRMED_OR_PROBABLE", "packet loss probabilmente reale: ICMP inviati e non ricevuti"
	}
	return "NEEDS_EXTERNAL_VALIDATION", "packet loss da verificare con ping/tracert esterni"
}

func reliabilityConclusionFromCounters(sent, received, dns, backpressure, schedulerSkip, expiredBeforeSend, noSample uint64, confidence string) string {
	loss := rawPacketLoss(sent, received)
	if !loss.Available {
		switch {
		case dns > 0:
			return "DNS error, non packet loss ICMP"
		case backpressure > 0 || schedulerSkip > 0 || expiredBeforeSend > 0 || noSample > 0:
			return "misura non inviata/non verificata, non packet loss ICMP"
		default:
			return "misura non verificata"
		}
	}
	if loss.Lost == 0 {
		return "misura affidabile: nessuna perdita ICMP RAW"
	}
	if strings.EqualFold(confidence, "Bassa") {
		return fmt.Sprintf("perdita %s%% sospetta: possibile artefatto locale", FormatPercent(loss.Percent, 1))
	}
	if strings.EqualFold(confidence, "Alta") {
		return fmt.Sprintf("perdita %s%% probabilmente reale", FormatPercent(loss.Percent, 1))
	}
	return fmt.Sprintf("perdita %s%% da verificare", FormatPercent(loss.Percent, 1))
}

func schedulerConfidenceFromDiagnostics(active, queued, maxConcurrent int, delayMaxMs int64, backpressure uint64) string {
	if maxConcurrent <= 0 {
		return "Non verificata"
	}
	if queued > maxConcurrent || delayMaxMs > 6000 || backpressure > 0 && queued > 0 {
		return "Bassa"
	}
	if queued > 0 || active >= maxConcurrent || delayMaxMs > 2500 || backpressure > 0 {
		return "Media"
	}
	return "Alta"
}

func externalPingConclusion(programLoss float64, programConfidence string, ping ExternalValidationParsed) string {
	if ping.Sent == 0 {
		return "validazione esterna non verificabile"
	}
	if programLoss > 0 && ping.LossPercent <= 0 && strings.EqualFold(programConfidence, "Bassa") {
		return "ping esterno non conferma: possibile falso positivo locale"
	}
	if programLoss > 0 && ping.LossPercent > 0 {
		return "ping esterno conferma perdita"
	}
	if programLoss <= 0 && ping.LossPercent <= 0 {
		return "coerente: nessuna perdita"
	}
	if programLoss <= 0 && ping.LossPercent > 0 {
		return "ping esterno rileva perdita non presente nella finestra programma"
	}
	return "confronto da interpretare"
}
