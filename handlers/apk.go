package handlers

import (
	"net/http"
	"os"
	"path/filepath"
)

func apkPath() string {
	if p := os.Getenv("ANDROID_APK_PATH"); p != "" {
		return p
	}
	return "static/goshelf.apk"
}

func ApkAvailable() bool {
	st, err := os.Stat(apkPath())
	return err == nil && !st.IsDir() && st.Size() > 0
}

// AndroidAPK serves the GoShelf Android package. Unauthenticated so it can
// be installed before signing in.
func (h *Handlers) AndroidAPK(w http.ResponseWriter, r *http.Request) {
	path := apkPath()
	st, err := os.Stat(path)
	if err != nil || st.IsDir() || st.Size() == 0 {
		http.Error(w, "Android app is not available on this server", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", `attachment; filename="goshelf.apk"`)
	http.ServeFile(w, r, path)
}

func apkAbs() string {
	p := apkPath()
	if filepath.IsAbs(p) {
		return p
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}
