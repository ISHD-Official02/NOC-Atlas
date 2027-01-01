package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"nocmaterialpro.local/suite/internal/core"
	"testing"
)

func TestPhase2TruncatedScreenshot(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()[:len(buf.Bytes())-12]
	if _, err := png.Decode(bytes.NewReader(data)); err == nil {
		t.Fatal("fixture not truncated")
	}
	s := New(core.NewAppState(t.TempDir()), nil, "test", nil)
	raw, _ := json.Marshal(screenshotSaveReq{Section: "Monitor", ImageData: base64.StdEncoding.EncodeToString(data)})
	w := httptest.NewRecorder()
	s.screenshotSave(w, httptest.NewRequest(http.MethodPost, "/api/screenshots/save", bytes.NewReader(raw)))
	t.Logf("invalid PNG HTTP status=%d", w.Code)
	if w.Code == http.StatusOK {
		t.Fail()
	}
}
func TestPhase2BulkRequiredPeriods(t *testing.T) {
	s := New(core.NewAppState(t.TempDir()), nil, "test", nil)
	for _, period := range []string{"1h", "3h", "6h", "12h", "24h", "7d", "30d"} {
		_, ok := s.bulkScreenshotFolder("20261128_120000_a1b2c3d4", period)
		t.Logf("period=%s accepted=%t", period, ok)
		if !ok {
			t.Fail()
		}
	}
}
