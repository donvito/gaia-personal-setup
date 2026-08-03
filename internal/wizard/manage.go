package wizard

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
	"github.com/donvitocodes/gaia-setup-personal/internal/dockerx"
	"github.com/donvitocodes/gaia-setup-personal/internal/provision"
)

func (s *Server) registerManageRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/instances", s.handleInstances)
	mux.HandleFunc("/api/instance/start", s.handleInstanceStart)
	mux.HandleFunc("/api/instance/stop", s.handleInstanceStop)
	mux.HandleFunc("/api/instance/open", s.handleInstanceOpen)
	mux.HandleFunc("/api/instance/destroy", s.handleInstanceDestroy)
	mux.HandleFunc("/api/backups", s.handleBackups)
	mux.HandleFunc("/api/update", s.handleUpdate)
	mux.HandleFunc("/api/doctor", s.handleDoctor)
}

type idBody struct {
	ID         string `json:"id"`
	DeleteData bool   `json:"deleteData"`
}

func (s *Server) decodeID(r *http.Request) (idBody, error) {
	var body idBody
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	}
	body.ID = config.Slugify(strings.TrimSpace(body.ID))
	if body.ID == "" {
		return body, fmt.Errorf("id is required")
	}
	return body, nil
}

func (s *Server) handleInstances(w http.ResponseWriter, r *http.Request) {
	man, err := config.LoadManifest(s.Home)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	type row struct {
		config.Instance
		Running       bool   `json:"running"`
		ContainerOK   bool   `json:"containerExists"`
		DashboardURL  string `json:"dashboardUrl"`
		HasRuntime    bool   `json:"hasRuntime"`
	}
	out := make([]row, 0, len(man.Instances))
	for _, inst := range man.Instances {
		cname := inst.Container
		if cname == "" {
			cname = config.ContainerName(inst.ID)
		}
		exists, _ := dockerx.ContainerExists(cname)
		running := false
		if exists {
			running, _ = dockerx.ContainerRunning(cname)
		}
		rtPath := filepath.Join(inst.DataDir, "gaia-runtime.json")
		_, rtErr := os.Stat(rtPath)
		out = append(out, row{
			Instance:     inst,
			Running:      running,
			ContainerOK:  exists,
			DashboardURL: fmt.Sprintf("http://127.0.0.1:%d", inst.DashboardPort),
			HasRuntime:   rtErr == nil,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"home":      s.Home,
		"instances": out,
		"count":     len(out),
	})
}

func (s *Server) handleInstanceStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := s.decodeID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	inst, err := s.getInstance(body.ID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if err := dockerx.Available(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	cname := inst.Container
	exists, _ := dockerx.ContainerExists(cname)
	if !exists {
		// recreate from runtime if possible
		_, err := provision.UpdateOne(s.Home, body.ID, provision.UpdateOptions{
			SkipPull:         true,
			NoBackup:         true,
			BackupMountFiles: false,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"ok":    false,
				"error": "container missing and could not recreate: " + err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "recreated and started", "id": body.ID})
		return
	}
	if err := dockerx.Start(cname); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "started", "id": body.ID})
}

func (s *Server) handleInstanceStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := s.decodeID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	inst, err := s.getInstance(body.ID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if err := dockerx.Stop(inst.Container); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "stopped", "id": body.ID})
}

func (s *Server) handleInstanceOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if r.Method == http.MethodPost {
		body, err := s.decodeID(r)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		id = body.ID
	} else {
		id = config.Slugify(id)
	}
	inst, err := s.getInstance(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	url := fmt.Sprintf("http://127.0.0.1:%d", inst.DashboardPort)
	_ = openURL(url)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "url": url, "id": id})
}

func (s *Server) handleInstanceDestroy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := s.decodeID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if err := provision.Destroy(s.Home, body.ID, body.DeleteData); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"message":    "removed",
		"id":         body.ID,
		"deleteData": body.DeleteData,
	})
}

func (s *Server) handleBackups(w http.ResponseWriter, r *http.Request) {
	id := config.Slugify(strings.TrimSpace(r.URL.Query().Get("id")))
	root := filepath.Join(s.Home, "backups")
	if id != "" {
		root = filepath.Join(root, id)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "backups": []string{}, "root": root})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	paths := make([]string, 0, len(entries))
	for _, e := range entries {
		paths = append(paths, filepath.Join(root, e.Name()))
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "backups": paths, "root": root})
}

func (s *Server) getInstance(id string) (*config.Instance, error) {
	man, err := config.LoadManifest(s.Home)
	if err != nil {
		return nil, err
	}
	inst := man.Get(id)
	if inst == nil {
		return nil, fmt.Errorf("unknown assistant %q", id)
	}
	if inst.Container == "" {
		inst.Container = config.ContainerName(inst.ID)
	}
	return inst, nil
}

func openURL(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	return c.Start()
}
