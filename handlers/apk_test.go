package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAndroidAPKServesFile(t *testing.T) {
	dir := t.TempDir()
	apk := filepath.Join(dir, "goshelf.apk")
	body := []byte("PK\x03\x04fake-apk")
	if err := os.WriteFile(apk, body, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANDROID_APK_PATH", apk)

	h := &Handlers{}
	req := httptest.NewRequest(http.MethodGet, "/android/goshelf.apk", nil)
	rec := httptest.NewRecorder()
	h.AndroidAPK(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/vnd.android.package-archive" {
		t.Fatalf("content-type %q", got)
	}
	if rec.Body.String() != string(body) {
		t.Fatalf("body mismatch")
	}
	if !ApkAvailable() {
		t.Fatal("expected apk available")
	}
}

func TestAndroidAPKMissing(t *testing.T) {
	t.Setenv("ANDROID_APK_PATH", filepath.Join(t.TempDir(), "missing.apk"))
	h := &Handlers{}
	req := httptest.NewRequest(http.MethodGet, "/android/goshelf.apk", nil)
	rec := httptest.NewRecorder()
	h.AndroidAPK(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	if ApkAvailable() {
		t.Fatal("expected apk unavailable")
	}
}
