package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultHermesImage = "nousresearch/hermes-agent:latest"
	ManifestName       = "instances.json"
	CustomersDir       = "instances"
	LogsDir            = "logs"
	ProductName        = "GAIA Personal"
)

// FolderMount is a host directory the assistant may read/write inside the container.
type FolderMount struct {
	// HostPath is an absolute path on the customer's computer.
	HostPath string `json:"hostPath"`
	// ContainerPath is where it appears inside the container (default /mnt/gaia/<name>).
	ContainerPath string `json:"containerPath,omitempty"`
	// ReadOnly mounts the folder read-only when true (recommended default).
	ReadOnly bool `json:"readOnly"`
	// Label is a short name for the UI (e.g. "Documents").
	Label string `json:"label,omitempty"`
}

// Home returns GAIA_HOME or platform default ~/GAIA-Personal.
func Home() (string, error) {
	if v := strings.TrimSpace(os.Getenv("GAIA_HOME")); v != "" {
		return filepath.Abs(v)
	}
	// Prefer product-specific env
	if v := strings.TrimSpace(os.Getenv("GAIA_PERSONAL_HOME")); v != "" {
		return filepath.Abs(v)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "GAIA-Personal"), nil
}

func HermesImage() string {
	if v := strings.TrimSpace(os.Getenv("GAIA_HERMES_IMAGE")); v != "" {
		return v
	}
	return DefaultHermesImage
}

type Instance struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Container     string        `json:"container"`
	DataDir       string        `json:"dataDir"`
	DashboardPort int           `json:"dashboardPort"`
	APIPort       int           `json:"apiPort"`
	DashboardUser string        `json:"dashboardUser"`
	Channel       string        `json:"channel,omitempty"`
	Provider      string        `json:"provider,omitempty"`
	Image         string        `json:"image"`
	CreatedAt     time.Time     `json:"createdAt"`
	SKU           string        `json:"sku,omitempty"`
	OwnerEmail    string        `json:"ownerEmail,omitempty"`
	Folders       []FolderMount `json:"folders,omitempty"`
}

type Manifest struct {
	Version   int        `json:"version"`
	Product   string     `json:"product"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Instances []Instance `json:"instances"`
}

func ManifestPath(home string) string {
	return filepath.Join(home, ManifestName)
}

func LoadManifest(home string) (*Manifest, error) {
	path := ManifestPath(home)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Manifest{Version: 1, Product: ProductName, Instances: []Instance{}}, nil
		}
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	if m.Instances == nil {
		m.Instances = []Instance{}
	}
	if m.Product == "" {
		m.Product = ProductName
	}
	return &m, nil
}

func SaveManifest(home string, m *Manifest) error {
	m.UpdatedAt = time.Now().UTC()
	if m.Version == 0 {
		m.Version = 1
	}
	m.Product = ProductName
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ManifestPath(home), data, 0o600)
}

func (m *Manifest) Get(id string) *Instance {
	for i := range m.Instances {
		if m.Instances[i].ID == id {
			return &m.Instances[i]
		}
	}
	return nil
}

func (m *Manifest) Upsert(inst Instance) {
	for i := range m.Instances {
		if m.Instances[i].ID == inst.ID {
			m.Instances[i] = inst
			return
		}
	}
	m.Instances = append(m.Instances, inst)
}

func (m *Manifest) Remove(id string) bool {
	out := m.Instances[:0]
	found := false
	for _, inst := range m.Instances {
		if inst.ID == id {
			found = true
			continue
		}
		out = append(out, inst)
	}
	m.Instances = out
	return found
}

func defaultBasePortsForGOOS(goos string) (dashboard, api int) {
	dashboard, api = 9121, 8643
	// Docker Desktop on Windows can fail binding localhost ports in the 8xxx/9xxx
	// range on some machines. The same mappings work when moved to 1xxxx, e.g.
	// 9121->19121 and 8643->18643. Keep Mac/Linux unchanged.
	if goos == "windows" {
		dashboard, api = 19121, 18643
	}
	return dashboard, api
}

func defaultBasePorts() (dashboard, api int) {
	dashboard, api = defaultBasePortsForGOOS(runtime.GOOS)
	if v := strings.TrimSpace(os.Getenv("GAIA_BASE_DASHBOARD_PORT")); v != "" {
		var p int
		if _, err := fmt.Sscanf(v, "%d", &p); err == nil && p > 0 {
			dashboard = p
		}
	}
	if v := strings.TrimSpace(os.Getenv("GAIA_BASE_API_PORT")); v != "" {
		var p int
		if _, err := fmt.Sscanf(v, "%d", &p); err == nil && p > 0 {
			api = p
		}
	}
	return dashboard, api
}

func (m *Manifest) NextPorts() (dashboard, api int) {
	usedD := map[int]bool{}
	usedA := map[int]bool{}
	for _, inst := range m.Instances {
		usedD[inst.DashboardPort] = true
		usedA[inst.APIPort] = true
	}
	dashboard, api = defaultBasePorts()
	for usedD[dashboard] {
		dashboard++
	}
	for usedA[api] {
		api++
	}
	return dashboard, api
}

func EnsureHome(home string) error {
	dirs := []string{
		home,
		filepath.Join(home, CustomersDir),
		filepath.Join(home, LogsDir),
		filepath.Join(home, "backups"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	if _, err := os.Stat(ManifestPath(home)); os.IsNotExist(err) {
		return SaveManifest(home, &Manifest{Version: 1, Product: ProductName, Instances: []Instance{}})
	}
	return nil
}

func CustomerDir(home, id string) string {
	return filepath.Join(home, CustomersDir, id)
}

func ContainerName(id string) string {
	return "gaia-personal-" + id
}

// DashboardHost returns a per-instance localhost hostname so browser
// session cookies do not collide across multiple dashboards on 127.0.0.1.
// Modern OS/browsers resolve *.localhost to loopback (RFC 6761).
//
// Why not 127.0.0.1 for all?
// Hermes sets cookies hermes_session_* with Path=/ and no Domain.
// Cookies are host-scoped, NOT port-scoped — so 127.0.0.1:9121 and
// 127.0.0.1:9122 share one cookie jar and log each other out.
func DashboardHost(instanceID string) string {
	id := Slugify(instanceID)
	if id == "" {
		id = "assistant"
	}
	// Force GAIA_DASHBOARD_HOST=127.0.0.1 to restore old behaviour (single session).
	if v := strings.TrimSpace(os.Getenv("GAIA_DASHBOARD_HOST")); v != "" {
		if v == "127.0.0.1" || v == "localhost" {
			return v
		}
		// allow template like "{id}.localhost"
		return strings.ReplaceAll(v, "{id}", id)
	}
	return id + ".localhost"
}

// DashboardURL is the browser URL for an instance's Hermes dashboard.
func DashboardURL(instanceID string, port int) string {
	return fmt.Sprintf("http://%s:%d", DashboardHost(instanceID), port)
}

func PlatformLabel() string {
	return fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
}

func Superify(s string) string { return Slugify(s) }

func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "assistant"
	}
	if len(out) > 40 {
		out = out[:40]
		out = strings.Trim(out, "-")
	}
	return out
}

// NormalizeMount fills defaults and validates host path exists and is a directory.
func NormalizeMount(m FolderMount) (FolderMount, error) {
	m.HostPath = strings.TrimSpace(m.HostPath)
	if m.HostPath == "" {
		return m, fmt.Errorf("folder hostPath is required")
	}
	// Expand ~
	if strings.HasPrefix(m.HostPath, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return m, err
		}
		if m.HostPath == "~" {
			m.HostPath = home
		} else if strings.HasPrefix(m.HostPath, "~/") {
			m.HostPath = filepath.Join(home, m.HostPath[2:])
		}
	}
	abs, err := filepath.Abs(m.HostPath)
	if err != nil {
		return m, err
	}
	m.HostPath = abs
	st, err := os.Stat(m.HostPath)
	if err != nil {
		return m, fmt.Errorf("folder %q: %w", m.HostPath, err)
	}
	if !st.IsDir() {
		return m, fmt.Errorf("folder %q is not a directory", m.HostPath)
	}
	if m.Label == "" {
		m.Label = filepath.Base(m.HostPath)
	}
	if m.ContainerPath == "" {
		safe := Superify(m.Label)
		if safe == "" {
			safe = "folder"
		}
		m.ContainerPath = "/mnt/gaia/" + safe
	}
	if !strings.HasPrefix(m.ContainerPath, "/") {
		return m, fmt.Errorf("containerPath must be absolute: %s", m.ContainerPath)
	}
	// Block dangerous mounts
	blocked := []string{"/", "/etc", "/var/run/docker.sock", "/root", "/boot", "/sys", "/proc"}
	for _, b := range blocked {
		if m.HostPath == b || m.ContainerPath == b {
			return m, fmt.Errorf("refusing to mount sensitive path %q", b)
		}
	}
	if strings.Contains(m.HostPath, "docker.sock") {
		return m, fmt.Errorf("refusing to mount docker.sock")
	}
	return m, nil
}

// DockerVolumeArg returns the -v argument fragment (without leading -v).
func (m FolderMount) DockerVolumeArg() string {
	mode := "rw"
	if m.ReadOnly {
		mode = "ro"
	}
	return fmt.Sprintf("%s:%s:%s", m.HostPath, m.ContainerPath, mode)
}
