package core

import (
	"testing"
	"time"
)

func TestAppendBoundedHistoryCapsAndKeepsNewest(t *testing.T) {
	points := make([]HistoryPoint, 0, 3)
	for i := 0; i < 5; i++ {
		points = appendBoundedHistory(points, HistoryPoint{Time: time.Unix(int64(i), 0), Latency: int64(i)}, 3)
	}
	if len(points) != 3 {
		t.Fatalf("expected bounded length 3, got %d", len(points))
	}
	if points[0].Latency != 2 || points[2].Latency != 4 {
		t.Fatalf("expected newest samples [2..4], got %#v", points)
	}
}

func TestMemoryHistoryLimitForLargeInstallations(t *testing.T) {
	st := defaultSettings()
	st.InMemoryHistoryPoints = 5000
	cases := []struct{ monitors, want int }{{50, 5000}, {100, 1800}, {200, 1200}, {300, 900}}
	for _, tc := range cases {
		if got := memoryHistoryLimitFor(st, tc.monitors); got != tc.want {
			t.Fatalf("monitors=%d expected %d, got %d", tc.monitors, tc.want, got)
		}
	}
}

func TestMemoryHistoryLimitHonorsSafetyBounds(t *testing.T) {
	st := defaultSettings()
	st.InMemoryHistoryPoints = 1
	if got := memoryHistoryLimitFor(st, 1); got != 120 {
		t.Fatalf("expected lower safety bound 120, got %d", got)
	}
	st.InMemoryHistoryPoints = 999999
	if got := memoryHistoryLimitFor(st, 1); got != 20000 {
		t.Fatalf("expected upper safety bound 20000, got %d", got)
	}
}
