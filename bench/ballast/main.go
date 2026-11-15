// Ballast fills memory and disk by exact amounts so resume time can be measured against sandbox size.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

const mib = 1 << 20

var (
	mu      sync.Mutex
	blocks  [][]byte
	memSum  = sha256.New()
	memMB   int
	files   = map[string]string{}
	started = time.Now()
	wakes   int
)

func fill(b []byte, kind string) {
	switch kind {
	case "zero":
		for i := 0; i < len(b); i += 4096 {
			b[i] = 0
		}
	case "text":
		const s = "the quick brown fox jumps over the lazy dog 0123456789\n"
		for i := range b {
			b[i] = s[i%len(s)]
		}
	default:
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
	}
}

func mbParam(r *http.Request) (int, error) {
	return strconv.Atoi(r.URL.Query().Get("mb"))
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		wakes++
		mu.Unlock()
		io.WriteString(w, "ok\n")
	})
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "pong\n") })

	http.HandleFunc("/mem", func(w http.ResponseWriter, r *http.Request) {
		n, err := mbParam(r)
		if err != nil || n <= 0 {
			http.Error(w, "mb must be a positive integer", 400)
			return
		}
		kind := r.URL.Query().Get("kind")
		t := time.Now()
		mu.Lock()
		defer mu.Unlock()
		for i := 0; i < n; i++ {
			b := make([]byte, mib)
			fill(b, kind)
			memSum.Write(b)
			blocks = append(blocks, b)
		}
		memMB += n
		reply(w, map[string]any{"mem_mb": memMB, "ms": time.Since(t).Milliseconds()})
	})

	http.HandleFunc("/fs", func(w http.ResponseWriter, r *http.Request) {
		n, err := mbParam(r)
		dir := r.URL.Query().Get("dir")
		if err != nil || n <= 0 || dir == "" {
			http.Error(w, "mb and dir are required", 400)
			return
		}
		kind := r.URL.Query().Get("kind")
		t := time.Now()
		if err := os.MkdirAll(dir, 0o755); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		path := filepath.Join(dir, fmt.Sprintf("ballast-%d.bin", time.Now().UnixNano()))
		f, err := os.Create(path)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		h := sha256.New()
		b := make([]byte, mib)
		for i := 0; i < n; i++ {
			fill(b, kind)
			h.Write(b)
			if _, err := f.Write(b); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		}
		if err := f.Sync(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		f.Close()
		mu.Lock()
		files[path] = hex.EncodeToString(h.Sum(nil))
		mu.Unlock()
		reply(w, map[string]any{"path": path, "mb": n, "ms": time.Since(t).Milliseconds()})
	})

	// Reads back every byte of memory and every file: proves state survived and pays any lazy-restore cost.
	http.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		mu.Lock()
		defer mu.Unlock()
		h := sha256.New()
		for _, b := range blocks {
			h.Write(b)
		}
		memOK := hex.EncodeToString(h.Sum(nil)) == hex.EncodeToString(memSum.Sum(nil))
		memMs := time.Since(t).Milliseconds()
		bad := []string{}
		for path, want := range files {
			f, err := os.Open(path)
			if err != nil {
				bad = append(bad, path)
				continue
			}
			fh := sha256.New()
			_, err = io.Copy(fh, f)
			f.Close()
			if err != nil || hex.EncodeToString(fh.Sum(nil)) != want {
				bad = append(bad, path)
			}
		}
		reply(w, map[string]any{"mem_ok": memOK, "mem_mb": memMB, "mem_read_ms": memMs, "files": len(files), "bad_files": bad, "total_ms": time.Since(t).Milliseconds()})
	})

	http.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		reply(w, map[string]any{"mem_mb": memMB, "files": len(files), "wakes": wakes, "uptime_s": time.Since(started).Seconds()})
	})

	log.Fatal(http.ListenAndServe(":80", nil))
}
