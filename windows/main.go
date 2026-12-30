// Leonida Companion — Windows desktop app.
//
// A single offline .exe: the whole companion (map, places, secrets,
// cheats, 100% tracker) is embedded in this binary and served to an
// embedded WebView2 window on 127.0.0.1 only. Nothing leaves the PC;
// progress (ticks, stars, notes) is stored locally in the WebView2
// profile under %LOCALAPPDATA%\LeonidaCompanion.
//
// Unofficial fan project. Not affiliated with Rockstar Games or
// Take-Two Interactive.
package main

import (
	_ "embed"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/jchv/go-webview2"
)

//go:embed index.html
var indexHTML []byte

const (
	appName    = "Leonida Companion"
	version    = "2.1"
	healthBody = "leonida-companion-v" + version
	// A fixed loopback port keeps the page origin stable, so saved
	// progress is found again on every launch.
	preferredPort = 17361
)

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(indexHTML)
	})
	mux.HandleFunc("/__leonida_health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, healthBody)
	})
	return mux
}

// startServer serves the embedded app on loopback and returns its URL.
// If another copy of the app is already serving, that URL is reused.
func startServer() (string, error) {
	addr := fmt.Sprintf("127.0.0.1:%d", preferredPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Port taken: is it us?
		client := &http.Client{Timeout: 800 * time.Millisecond}
		resp, herr := client.Get("http://" + addr + "/__leonida_health")
		if herr == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if string(body) == healthBody {
				return "http://" + addr + "/", nil
			}
		}
		// Something else owns the port; fall back to any free port.
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", err
		}
	}
	go func() { _ = http.Serve(ln, handler()) }()
	return "http://" + ln.Addr().String() + "/", nil
}

func dataPath() string {
	base, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil || base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "LeonidaCompanion", "WebView2")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func main() {
	url, err := startServer()
	if err != nil {
		// Nothing sensible to show without a server; exit quietly
		// rather than leaving a zombie process behind.
		return
	}

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  dataPath(),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  appName,
			Width:  1280,
			Height: 860,
			IconId: 2, // RT_GROUP_ICON id written by rsrc (manifest is 1)
			Center: true,
		},
	})
	if w == nil {
		// WebView2 runtime missing (rare on Windows 10/11): fall back
		// to the default browser and keep serving until killed.
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		select {}
	}
	defer w.Destroy()
	w.SetSize(900, 600, webview2.HintMin)
	w.Navigate(url)
	w.Run()
}
