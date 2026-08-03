package wizard

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
	"github.com/donvitocodes/gaia-setup-personal/internal/provision"
)

type Server struct {
	Addr          string
	UIFile        string
	TemplatesRoot string
	Home          string
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"product": config.ProductName,
			"home":    s.Home,
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})
	mux.HandleFunc("/api/provision", s.handleProvision)
	mux.HandleFunc("/api/instances", s.handleInstances)
	mux.HandleFunc("/api/pick-folder", s.handlePickFolder)
	mux.HandleFunc("/", s.handleUI)
	return mux
}

func (s *Server) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if s.UIFile != "" {
		if _, err := os.Stat(s.UIFile); err == nil {
			http.ServeFile(w, r, s.UIFile)
			return
		}
	}
	http.Error(w, "wizard UI not found — ui/wizard.html missing", http.StatusInternalServerError)
}

func (s *Server) handleInstances(w http.ResponseWriter, r *http.Request) {
	man, err := config.LoadManifest(s.Home)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "instances": man.Instances})
}

// handlePickFolder opens a native OS folder dialog (must run gaia-setup-personal wizard, not file://).
func (s *Server) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	path, err := PickFolder()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      false,
			"error":   err.Error(),
			"path":    "",
			"cancelled": false,
		})
		return
	}
	if path == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":        true,
			"cancelled": true,
			"path":      "",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"cancelled": false,
		"path":      path,
	})
}

func (s *Server) handleProvision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req provision.Request
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.DashboardUser == "" {
		var raw map[string]any
		_ = json.Unmarshal(body, &raw)
		if v, ok := raw["dashUser"].(string); ok {
			req.DashboardUser = v
		}
		if v, ok := raw["dashPass"].(string); ok && req.DashboardPassword == "" {
			req.DashboardPassword = v
		}
	}

	res, err := provision.Run(s.Home, &req, s.TemplatesRoot)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"status":        "ready",
		"tenantId":      res.Instance.ID,
		"dashboardUrl":  res.DashboardURL,
		"containerName": res.ContainerName,
		"dataDir":       res.DataDir,
		"folders":       res.Folders,
		"message":       res.Message,
		"dryRun":        res.DryRun,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) ListenAndServe() error {
	addr := s.Addr
	if addr == "" {
		addr = "127.0.0.1:8788"
	}
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	if !strings.HasPrefix(addr, "127.0.0.1") && !strings.HasPrefix(addr, "localhost") {
		return fmt.Errorf("wizard must bind loopback only, got %s", addr)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Printf("%s wizard: http://%s\n", config.ProductName, ln.Addr().String())
	fmt.Printf("GAIA_HOME=%s\n", s.Home)
	return http.Serve(ln, s.handler())
}

func FindUI(explicit string) string {
	if explicit != "" {
		return explicit
	}
	candidates := []string{
		"ui/wizard.html",
		filepath.Join("..", "ui", "wizard.html"),
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "ui", "wizard.html"),
			filepath.Join(dir, "wizard.html"),
		)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}

func FindTemplates(explicit string) string {
	if explicit != "" {
		return explicit
	}
	for _, c := range []string{"templates", filepath.Join("..", "templates")} {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	if ex, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(ex), "templates")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}
