package core

import "testing"

func TestStableV100DefaultTransportIsHTTPSOnly(t *testing.T) {
	st := defaultSettings()
	if st.DashboardTransportMode != "https" {
		t.Fatalf("default transport=%q, want https", st.DashboardTransportMode)
	}
	if !st.DashboardHTTPSEnabled {
		t.Fatal("HTTPS must be enabled by default")
	}
	if st.DashboardPort != 0 {
		t.Fatalf("retired HTTP port=%d, want 0", st.DashboardPort)
	}
	if st.DashboardHTTPSPort != 55281 {
		t.Fatalf("default HTTPS port=%d, want 55281", st.DashboardHTTPSPort)
	}
}

func TestStableV100TransportNormalizationRejectsLegacyHTTPModes(t *testing.T) {
	for _, mode := range []string{"", "https", "http_https", "http", "dual", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			st := normalizeSettings(Settings{
				DashboardTransportMode: mode,
				DashboardHTTPSEnabled:  false,
				DashboardPort:          55280,
				DashboardHTTPSPort:     55281,
			})
			if st.DashboardTransportMode != "https" || !st.DashboardHTTPSEnabled || st.DashboardPort != 0 {
				t.Fatalf("legacy mode=%q normalized to mode=%q https=%v httpPort=%d; want https/true/0", mode, st.DashboardTransportMode, st.DashboardHTTPSEnabled, st.DashboardPort)
			}
		})
	}
}
