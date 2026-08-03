package provision

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
	"github.com/donvitocodes/gaia-setup-personal/internal/dockerx"
)

// Request is the wizard / CLI provision payload.
type Request struct {
	ID                string               `json:"id"`
	AssistantName     string               `json:"assistantName"`
	OwnerName         string               `json:"ownerName"`
	OwnerEmail        string               `json:"ownerEmail"`
	UseCase           string               `json:"useCase"`
	SKU               string               `json:"sku"`
	Provider          string               `json:"provider"`
	BaseURL           string               `json:"baseUrl"`
	APIKey            string               `json:"apiKey"`
	ModelID           string               `json:"modelId"`
	Channel           string               `json:"channel"`
	BotToken          string               `json:"botToken"`
	Allowlist         string               `json:"allowlist"`
	DashboardUser     string               `json:"dashboardUsername"`
	DashboardPassword string               `json:"dashboardPassword"`
	Folders           []config.FolderMount `json:"folders"`
	SkipPull          bool                 `json:"skipPull"`
	DryRun            bool                 `json:"dryRun"`
}

type Result struct {
	Instance      config.Instance `json:"instance"`
	DashboardURL  string          `json:"dashboardUrl"`
	ContainerName string          `json:"containerName"`
	DataDir       string          `json:"dataDir"`
	Folders       []config.FolderMount `json:"folders"`
	DryRun        bool            `json:"dryRun"`
	Message       string          `json:"message"`
}

func LoadRequestFile(path string) (*Request, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *Request) Normalize() error {
	if r.AssistantName == "" && r.ID == "" {
		return fmt.Errorf("assistantName or id is required")
	}
	if r.ID == "" {
		r.ID = config.Slugify(r.AssistantName)
	} else {
		r.ID = config.Slugify(r.ID)
	}
	if r.AssistantName == "" {
		r.AssistantName = r.ID
	}
	if r.DashboardUser == "" {
		r.DashboardUser = "admin"
	}
	if r.Provider == "" {
		r.Provider = "openrouter"
	}
	if r.Channel == "" {
		r.Channel = "telegram"
	}
	if r.SKU == "" {
		switch r.UseCase {
		case "work":
			r.SKU = "personal"
		case "sme":
			r.SKU = "sme"
		case "family":
			r.SKU = "family"
		default:
			r.SKU = "personal"
		}
	}

	// Normalize folders
	norm := make([]config.FolderMount, 0, len(r.Folders))
	seenHost := map[string]bool{}
	seenCont := map[string]bool{}
	for _, f := range r.Folders {
		nf, err := config.NormalizeMount(f)
		if err != nil {
			return err
		}
		if seenHost[nf.HostPath] {
			return fmt.Errorf("duplicate host folder: %s", nf.HostPath)
		}
		if seenCont[nf.ContainerPath] {
			return fmt.Errorf("duplicate container path: %s", nf.ContainerPath)
		}
		seenHost[nf.HostPath] = true
		seenCont[nf.ContainerPath] = true
		norm = append(norm, nf)
	}
	r.Folders = norm

	if !r.DryRun {
		if strings.TrimSpace(r.APIKey) == "" {
			return fmt.Errorf("apiKey is required (your own LLM key)")
		}
		if strings.TrimSpace(r.DashboardPassword) == "" {
			return fmt.Errorf("dashboardPassword is required")
		}
		if len(r.DashboardPassword) < 10 {
			return fmt.Errorf("dashboardPassword must be at least 10 characters")
		}
	}
	return nil
}

func randomSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func writeEnvFile(dir string, req *Request) error {
	var lines []string
	switch strings.ToLower(req.Provider) {
	case "openai":
		lines = append(lines, "OPENAI_API_KEY="+req.APIKey)
	case "other":
		lines = append(lines, "OPENAI_API_KEY="+req.APIKey)
		if req.BaseURL != "" {
			lines = append(lines, "OPENAI_BASE_URL="+req.BaseURL)
		}
	default:
		lines = append(lines, "OPENROUTER_API_KEY="+req.APIKey)
	}

	ch := strings.ToLower(req.Channel)
	if req.BotToken != "" {
		if ch == "discord" {
			lines = append(lines, "DISCORD_BOT_TOKEN="+req.BotToken)
		} else {
			lines = append(lines, "TELEGRAM_BOT_TOKEN="+req.BotToken)
		}
	}
	if req.Allowlist != "" {
		if ch == "discord" {
			lines = append(lines, "DISCORD_ALLOWED_USERS="+req.Allowlist)
		} else {
			lines = append(lines, "TELEGRAM_ALLOWED_USERS="+req.Allowlist)
		}
	}
	if req.OwnerName != "" {
		lines = append(lines, "GAIA_OWNER_NAME="+req.OwnerName)
	}
	if req.OwnerEmail != "" {
		lines = append(lines, "GAIA_OWNER_EMAIL="+req.OwnerEmail)
	}
	if req.AssistantName != "" {
		lines = append(lines, "GAIA_ASSISTANT_NAME="+req.AssistantName)
	}
	if req.ModelID != "" {
		lines = append(lines, "GAIA_PREFERRED_MODEL="+req.ModelID)
	}

	// Document mounted folders for the agent / human
	if len(req.Folders) > 0 {
		var parts []string
		for _, f := range req.Folders {
			mode := "rw"
			if f.ReadOnly {
				mode = "ro"
			}
			parts = append(parts, fmt.Sprintf("%s -> %s (%s)", f.Label, f.ContainerPath, mode))
		}
		lines = append(lines, "GAIA_MOUNTED_FOLDERS="+strings.Join(parts, "; "))
	}

	content := strings.Join(lines, "\n") + "\n"
	return os.WriteFile(filepath.Join(dir, ".env"), []byte(content), 0o600)
}

func writeFoldersReadme(dir string, folders []config.FolderMount) error {
	var b strings.Builder
	b.WriteString("# Folders this assistant can access\n\n")
	b.WriteString("These host folders are bind-mounted into the Docker container.\n")
	b.WriteString("The assistant can use tools to read (and write if not read-only) files under the container paths.\n\n")
	if len(folders) == 0 {
		b.WriteString("_No extra folders mounted._ Only Hermes data under `/opt/data` is available.\n")
	} else {
		b.WriteString("| Label | On your computer | Inside assistant | Mode |\n")
		b.WriteString("|-------|------------------|------------------|------|\n")
		for _, f := range folders {
			mode := "read-write"
			if f.ReadOnly {
				mode = "read-only"
			}
			b.WriteString(fmt.Sprintf("| %s | `%s` | `%s` | %s |\n", f.Label, f.HostPath, f.ContainerPath, mode))
		}
	}
	b.WriteString("\n## Tips\n\n")
	b.WriteString("- Prefer **read-only** for archives and photo libraries.\n")
	b.WriteString("- Use a dedicated project folder instead of your entire home directory.\n")
	b.WriteString("- Re-run provision/update after changing folder access (container must be recreated).\n")
	return os.WriteFile(filepath.Join(dir, "FOLDERS.md"), []byte(b.String()), 0o644)
}

func copySKUTemplate(sku, destDir string, templatesRoot string) error {
	if templatesRoot == "" {
		return nil
	}
	src := filepath.Join(templatesRoot, sku, "config.yaml")
	data, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.WriteFile(filepath.Join(destDir, "config.yaml"), data, 0o644)
}

// writeModelConfig appends/sets Hermes model defaults chosen in the wizard.
func writeModelConfig(destDir string, req *Request) error {
	if strings.TrimSpace(req.ModelID) == "" {
		return nil
	}
	path := filepath.Join(destDir, "config.yaml")
	existing, _ := os.ReadFile(path)

	provider := "openrouter"
	baseURL := "https://openrouter.ai/api/v1"
	switch strings.ToLower(req.Provider) {
	case "openai":
		provider = "openai"
		baseURL = "https://api.openai.com/v1"
	case "other":
		provider = "custom"
		if req.BaseURL != "" {
			baseURL = req.BaseURL
		} else {
			baseURL = ""
		}
	}

	// Strip any leading openrouter/ if user pasted it for openrouter provider
	model := strings.TrimSpace(req.ModelID)
	if provider == "openrouter" {
		model = strings.TrimPrefix(model, "openrouter/")
	}

	block := "\n# ── Model (set by GAIA Personal installer) ─────────────────────────\n"
	block += "model:\n"
	block += fmt.Sprintf("  default: %q\n", model)
	block += fmt.Sprintf("  provider: %q\n", provider)
	if baseURL != "" {
		block += fmt.Sprintf("  base_url: %q\n", baseURL)
	}

	// If template already has a model: section, replace is complex — append wins if Hermes merges last-key; safer rewrite simple file.
	// Prefer: if file has only gaia/tool sections, append. If model: exists, leave append and also write model.default via sidecar.
	out := string(existing)
	if strings.Contains(out, "\nmodel:") || strings.HasPrefix(strings.TrimSpace(out), "model:") {
		// write dedicated override file Hermes may not read — still keep .env marker
		_ = os.WriteFile(filepath.Join(destDir, "gaia-model.yaml"), []byte(block), 0o644)
		// best-effort: rewrite config by appending override comment and model block at end
		// (YAML last key often overrides in simple loaders; Hermes may deep-merge — also set env below)
		out = out + "\n" + block
	} else {
		out = out + block
	}
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		return err
	}
	return nil
}

func Run(home string, req *Request, templatesRoot string) (*Result, error) {
	if err := req.Normalize(); err != nil {
		return nil, err
	}
	if err := config.EnsureHome(home); err != nil {
		return nil, err
	}

	man, err := config.LoadManifest(home)
	if err != nil {
		return nil, err
	}
	if existing := man.Get(req.ID); existing != nil {
		return nil, fmt.Errorf("instance %q already exists — destroy it first or choose another name", req.ID)
	}

	dataDir := config.CustomerDir(home, req.ID)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}

	if err := writeEnvFile(dataDir, req); err != nil {
		return nil, err
	}
	if err := writeFoldersReadme(dataDir, req.Folders); err != nil {
		return nil, err
	}
	if err := copySKUTemplate(req.SKU, dataDir, templatesRoot); err != nil {
		return nil, err
	}
	if err := writeModelConfig(dataDir, req); err != nil {
		return nil, err
	}

	meta := map[string]any{
		"id":            req.ID,
		"assistantName": req.AssistantName,
		"sku":           req.SKU,
		"provider":      req.Provider,
		"channel":       req.Channel,
		"folders":       req.Folders,
		"createdAt":     time.Now().UTC().Format(time.RFC3339),
		"installer":     "gaia-setup-personal",
	}
	metaBytes, _ := json.MarshalIndent(meta, "", "  ")
	_ = os.WriteFile(filepath.Join(dataDir, "gaia-meta.json"), metaBytes, 0o644)

	dashPort, apiPort := man.NextPorts()
	image := config.HermesImage()
	cname := config.ContainerName(req.ID)
	secret, err := randomSecret()
	if err != nil {
		return nil, err
	}

	inst := config.Instance{
		ID:            req.ID,
		Name:          req.AssistantName,
		Container:     cname,
		DataDir:       dataDir,
		DashboardPort: dashPort,
		APIPort:       apiPort,
		DashboardUser: req.DashboardUser,
		Channel:       req.Channel,
		Provider:      req.Provider,
		Image:         image,
		CreatedAt:     time.Now().UTC(),
		SKU:           req.SKU,
		OwnerEmail:    req.OwnerEmail,
		Folders:       req.Folders,
	}

	res := &Result{
		Instance:      inst,
		DashboardURL:  config.DashboardURL(req.ID, dashPort),
		ContainerName: cname,
		DataDir:       dataDir,
		Folders:       req.Folders,
		DryRun:        req.DryRun,
	}

	if req.DryRun {
		res.Message = "dry-run: wrote data dir + FOLDERS.md only; no container started"
		return res, nil
	}

	if err := dockerx.Available(); err != nil {
		return nil, err
	}
	if !req.SkipPull {
		if err := dockerx.Pull(image); err != nil {
			return nil, fmt.Errorf("pull image: %w", err)
		}
	}

	if ok, _ := dockerx.ContainerExists(cname); ok {
		_ = dockerx.RemoveContainer(cname, true)
	}

	if err := writeRuntime(dataDir, req.DashboardUser, req.DashboardPassword, secret); err != nil {
		return nil, err
	}

	if err := startContainer(inst, image, &RuntimeCreds{
		DashboardUser:     req.DashboardUser,
		DashboardPassword: req.DashboardPassword,
		DashboardSecret:   secret,
	}); err != nil {
		return nil, err
	}

	man.Upsert(inst)
	if err := config.SaveManifest(home, man); err != nil {
		return nil, err
	}

	res.Message = "provisioned"
	return res, nil
}

func Destroy(home, id string, deleteData bool) error {
	id = config.Slugify(id)
	man, err := config.LoadManifest(home)
	if err != nil {
		return err
	}
	inst := man.Get(id)
	cname := config.ContainerName(id)
	if inst != nil {
		cname = inst.Container
	}
	if ok, _ := dockerx.ContainerExists(cname); ok {
		_ = dockerx.RemoveContainer(cname, true)
	}
	if deleteData {
		dir := config.CustomerDir(home, id)
		if inst != nil && inst.DataDir != "" {
			dir = inst.DataDir
		}
		_ = os.RemoveAll(dir)
	}
	man.Remove(id)
	return config.SaveManifest(home, man)
}
