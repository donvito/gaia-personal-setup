package wizard

import (
	"encoding/json"
	"net"
	"net/http"
	"testing"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
)

func TestNormalizeAddr(t *testing.T) {
	got, err := NormalizeAddr("")
	if err != nil || got != "127.0.0.1:8788" {
		t.Fatalf("default: got %q err=%v", got, err)
	}
	got, err = NormalizeAddr(":8790")
	if err != nil || got != "127.0.0.1:8790" {
		t.Fatalf(":port: got %q err=%v", got, err)
	}
	if _, err := NormalizeAddr("0.0.0.0:8788"); err == nil {
		t.Fatal("expected non-loopback rejection")
	}
}

func TestProbeExisting(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	addr := ln.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":      true,
			"product": config.ProductName,
		})
	})
	go http.Serve(ln, mux)

	if !ProbeExisting(addr) {
		t.Fatal("expected ProbeExisting true for GAIA health endpoint")
	}
	if ProbeExisting("127.0.0.1:1") {
		t.Fatal("expected ProbeExisting false for closed port")
	}
}

func TestProbeExistingRejectsForeignService(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	addr := ln.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "product": "other"})
	})
	go http.Serve(ln, mux)

	if ProbeExisting(addr) {
		t.Fatal("expected ProbeExisting false for non-GAIA product")
	}
}
