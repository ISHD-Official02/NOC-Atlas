package core

import (
	"fmt"
	"strings"
	"testing"
)

func TestImport500DestinationsUniqueIDs(t *testing.T) {
	s := NewAppState(t.TempDir())
	s.mu.Lock()
	s.settings.SaveLatencyHistory = false
	s.mu.Unlock()
	s.StopLatency()
	var b strings.Builder
	b.WriteString("Nome;Host;Gruppo;Tag;IntervalloSec;TimeoutMs;WarningMs;CriticalMs\n")
	for i := 1; i <= 500; i++ {
		fmt.Fprintf(&b, "Test %03d;10.77.%d.%d;Bulk;test,300plus;30;1500;80;150\n", i, i/255, (i%254)+1)
	}
	res := s.ImportMonitors(b.String())
	s.StopLatency()
	if res.Imported != 500 || res.Skipped != 0 || len(res.Errors) != 0 {
		t.Fatalf("import inatteso: imported=%d skipped=%d errors=%v", res.Imported, res.Skipped, res.Errors)
	}
	snaps := s.LatencySnapshots(false)
	if len(snaps) != 500 {
		t.Fatalf("monitor presenti=%d, attesi=500", len(snaps))
	}
	ids := map[string]bool{}
	for _, m := range snaps {
		if ids[m.ID] {
			t.Fatalf("ID duplicato: %s", m.ID)
		}
		ids[m.ID] = true
		if m.EffectiveIntervalSec != 30 {
			t.Fatalf("intervallo errato per %s: %d", m.Host, m.EffectiveIntervalSec)
		}
	}
}
