// Serveur du Cockpit Explorateur : un seul binaire qui sert le front embarqué,
// répond en texte 80 colonnes aux clients terminal (curl) et, en phase 2,
// assure la signalisation WebRTC (/signal) et le snapshot (/api/snapshot).
package main

import (
	"bufio"
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"runtime"
	"strings"
	"time"

	"cockpit/term"
)

// dist est rempli par `npm run build` (vite outDir = server/dist).
//
//go:embed all:dist
var distFS embed.FS

var (
	dist      fs.FS
	indexHTML []byte
	started   = time.Now()
)

func main() {
	dist, _ = fs.Sub(distFS, "dist")
	indexHTML, _ = fs.ReadFile(dist, "index.html")
	if indexHTML == nil {
		log.Print("attention : front non construit (lancer `npm run build` dans web/)")
	}

	mux := newMux()

	// IP et PORT : fournis par l'hébergeur (alwaysdata, Render…). Par défaut :8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := net.JoinHostPort(os.Getenv("IP"), port) // gère aussi les IPv6
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Printf("écoute sur %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /signal", signalHandler)
	mux.HandleFunc("GET /api/snapshot", snapshotHandler)
	mux.HandleFunc("PUT /api/snapshot", snapshotHandler)
	mux.HandleFunc("GET /api/demo", demoAPI)
	mux.HandleFunc("POST /api/demo", demoAPI)
	mux.HandleFunc("POST /demo", demoTexte)
	mux.HandleFunc("GET /{path...}", root) // gère aussi /help (texte ou HTML)
	return mux
}

// wantsText : section 4 d'ARCHITECTURE.md.
func wantsText(r *http.Request) bool {
	switch r.URL.Query().Get("format") {
	case "txt":
		return true
	case "html":
		return false
	}
	return !strings.Contains(r.Header.Get("Accept"), "text/html")
}

func root(w http.ResponseWriter, r *http.Request) {
	// 1. Fichier statique réel (JS, CSS, icônes) : servi tel quel, quel que soit
	//    le client (le navigateur demande les scripts avec Accept: */*).
	p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if p != "" && p != "index.html" {
		if st, err := fs.Stat(dist, p); err == nil && !st.IsDir() {
			if strings.HasPrefix(p, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			http.ServeFileFS(w, r, dist, p)
			return
		}
	}

	// 2. Page : négociation texte / HTML.
	w.Header().Set("Vary", "Accept, User-Agent")
	if wantsText(r) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		var buf bytes.Buffer
		now := time.Now()
		ok := term.Render(&buf, r.URL.Path, now, demoDe(r, now))
		if !ok {
			w.WriteHeader(http.StatusNotFound)
		}
		w.Write(buf.Bytes())
		return
	}
	serveSPA(w, r)
}

// serveSPA renvoie index.html pour toute page (routage côté client).
func serveSPA(w http.ResponseWriter, r *http.Request) {
	if indexHTML == nil {
		http.Error(w, "front non construit : lancer `npm run build` dans web/", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(indexHTML)
}

// healthz : "ok" + mémoire du processus (preuve pour le défi Red Bull).
func healthz(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, "ok\nrss       %s\nheap      %.1f MiB\nsys       %.1f MiB\ngoroutines %d\nuptime    %s\n",
		rss(), float64(m.HeapAlloc)/(1<<20), float64(m.Sys)/(1<<20),
		runtime.NumGoroutine(), time.Since(started).Round(time.Second))
}

// rss lit VmRSS dans /proc/self/status (Linux, y compris image scratch).
func rss() string {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return "indisponible"
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		if v, ok := strings.CutPrefix(s.Text(), "VmRSS:"); ok {
			var kb float64
			fmt.Sscanf(strings.TrimSpace(v), "%f", &kb)
			return fmt.Sprintf("%.1f MiB", kb/1024)
		}
	}
	return "indisponible"
}
