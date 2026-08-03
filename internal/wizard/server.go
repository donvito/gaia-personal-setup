package wizard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
	"github.com/donvitocodes/gaia-setup-personal/internal/dockerx"
	"github.com/donvitocodes/gaia-setup-personal/internal/provision"
)

// ErrAlreadyRunning means another GAIA Personal wizard is already serving on the address.
var ErrAlreadyRunning = errors.New("wizard already running")

type Server struct {
	Addr          string
	UIFile        string
	DashboardFile string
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
			"brand":   "https://donvitocodes.com",
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})
	mux.HandleFunc("/api/provision", s.handleProvision)
	mux.HandleFunc("/api/pick-folder", s.handlePickFolder)
	mux.HandleFunc("/api/openrouter/models", s.handleOpenRouterModels)
	s.registerManageRoutes(mux)
	mux.HandleFunc("/setup", s.handleSetupUI)
	mux.HandleFunc("/dashboard", s.handleDashboardUI)
	mux.HandleFunc("/", s.handleHomeUI)
	return mux
}

func (s *Server) handleHomeUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// Prefer management dashboard for everyday users
	if p := FindDashboard(s.DashboardFile); p != "" {
		http.ServeFile(w, r, p)
		return
	}
	s.handleSetupUI(w, r)
}

func (s *Server) handleDashboardUI(w http.ResponseWriter, r *http.Request) {
	if p := FindDashboard(s.DashboardFile); p != "" {
		http.ServeFile(w, r, p)
		return
	}
	http.Error(w, "dashboard UI not found — ui/dashboard.html missing", http.StatusInternalServerError)
}

func (s *Server) handleSetupUI(w http.ResponseWriter, r *http.Request) {
	if s.UIFile != "" {
		if _, err := os.Stat(s.UIFile); err == nil {
			http.ServeFile(w, r, s.UIFile)
			return
		}
	}
	if p := FindUI(""); p != "" {
		http.ServeFile(w, r, p)
		return
	}
	http.Error(w, "wizard UI not found — ui/wizard.html missing", http.StatusInternalServerError)
}

func (s *Server) handleDoctor(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{
		"ok":      true,
		"home":    s.Home,
		"image":   config.HermesImage(),
		"product": config.ProductName,
	}
	if err := dockerx.Available(); err != nil {
		out["ok"] = false
		out["docker"] = err.Error()
		writeJSON(w, http.StatusOK, out)
		return
	}
	out["docker"] = "ok"
	out["dockerVersion"] = dockerx.Version()
	writeJSON(w, http.StatusOK, out)
}

type updateBody struct {
	ID            string `json:"id"`
	SkipPull      bool   `json:"skipPull"`
	NoBackup      bool   `json:"noBackup"`
	BackupMounts  bool   `json:"backupMounts"`
	Image         string `json:"image"`
	DryRun        bool   `json:"dryRun"`
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var body updateBody
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	}
	opt := provision.UpdateOptions{
		SkipPull:         body.SkipPull,
		NoBackup:         body.NoBackup,
		BackupMountFiles: body.BackupMounts,
		DryRun:           body.DryRun,
		Image:            body.Image,
	}
	if strings.TrimSpace(body.ID) != "" {
		res, err := provision.UpdateOne(s.Home, body.ID, opt)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error(), "result": res})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
		return
	}
	results, err := provision.UpdateAll(s.Home, opt)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error(), "results": results})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "results": results})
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

func NormalizeAddr(addr string) (string, error) {
	if addr == "" {
		addr = "127.0.0.1:8788"
	}
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	if !strings.HasPrefix(addr, "127.0.0.1") && !strings.HasPrefix(addr, "localhost") {
		return "", fmt.Errorf("wizard must bind loopback only, got %s", addr)
	}
	return addr, nil
}

// BaseURL returns the http://host:port URL for a loopback listen address.
func BaseURL(addr string) string {
	return "http://" + addr
}

// ProbeExisting reports whether a GAIA Personal wizard is already serving on addr.
func ProbeExisting(addr string) bool {
	addr, err := NormalizeAddr(addr)
	if err != nil {
		return false
	}
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(BaseURL(addr) + "/api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var body struct {
		OK      bool   `json:"ok"`
		Product string `json:"product"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&body); err != nil {
		return false
	}
	return body.OK && body.Product == config.ProductName
}

func looksLikeAddrInUse(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "address already in use") ||
		strings.Contains(msg, "only one usage of each socket address") ||
		(strings.Contains(msg, "bind:") && strings.Contains(msg, "in use"))
}

func portBusyHint(addr string, cause error) error {
	return fmt.Errorf("cannot start setup UI on %s: %w\n\n"+
		"Port %s is already in use (common if GAIA Personal Setup is already open).\n"+
		"Try one of these:\n"+
		"  1. Open http://%s/ in your browser — the dashboard may already be running\n"+
		"  2. Close the other GAIA Personal window, then start again\n"+
		"  3. Use another port: gaia-setup-personal wizard --addr 127.0.0.1:8789",
		addr, cause, addr, addr)
}

// Listen binds the loopback address. Call Serve with the returned listener.
func (s *Server) Listen() (net.Listener, error) {
	addr, err := NormalizeAddr(s.Addr)
	if err != nil {
		return nil, err
	}
	s.Addr = addr
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if ProbeExisting(addr) {
			return nil, fmt.Errorf("%w on %s", ErrAlreadyRunning, addr)
		}
		if looksLikeAddrInUse(err) {
			return nil, portBusyHint(addr, err)
		}
		return nil, fmt.Errorf("cannot start setup UI on %s: %w", addr, err)
	}
	return ln, nil
}

func (s *Server) Serve(ln net.Listener) error {
	fmt.Printf("%s wizard: http://%s\n", config.ProductName, ln.Addr().String())
	fmt.Printf("GAIA_HOME=%s\n", s.Home)
	return http.Serve(ln, s.handler())
}

func (s *Server) ListenAndServe() error {
	ln, err := s.Listen()
	if err != nil {
		return err
	}
	return s.Serve(ln)
}

func FindUI(explicit string) string {
	return findAsset(explicit, []string{
		"ui/wizard.html",
		filepath.Join("..", "ui", "wizard.html"),
		"wizard.html",
	}, "ui/wizard.html", "wizard.html")
}

func FindDashboard(explicit string) string {
	return findAsset(explicit, []string{
		"ui/dashboard.html",
		filepath.Join("..", "ui", "dashboard.html"),
		"dashboard.html",
	}, "ui/dashboard.html", "dashboard.html")
}

func findAsset(explicit string, rel []string, exeKids ...string) string {
	if explicit != "" {
		if st, err := os.Stat(explicit); err == nil && !st.IsDir() {
			abs, _ := filepath.Abs(explicit)
			return abs
		}
	}
	candidates := append([]string{}, rel...)
	if exe, err := os.Executable(); err == nil {
		// Resolve symlinks so dist/ copies and install paths work
		if real, err2 := filepath.EvalSymlinks(exe); err2 == nil {
			exe = real
		}
		dir := filepath.Dir(exe)
		for _, kid := range exeKids {
			candidates = append(candidates, filepath.Join(dir, kid))
		}
		// parent of bin/
		candidates = append(candidates, filepath.Join(dir, "..", "ui", filepath.Base(exeKids[0])))
	}
	// also walk cwd parents a bit
	if cwd, err := os.Getwd(); err == nil {
		dir := cwd
		for i := 0; i < 4; i++ {
			for _, kid := range exeKids {
				candidates = append(candidates, filepath.Join(dir, kid))
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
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
	cands := []string{"templates", filepath.Join("..", "templates")}
	if ex, err := os.Executable(); err == nil {
		if real, err2 := filepath.EvalSymlinks(ex); err2 == nil {
			ex = real
		}
		dir := filepath.Dir(ex)
		cands = append(cands, filepath.Join(dir, "templates"), filepath.Join(dir, "..", "templates"))
	}
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}
