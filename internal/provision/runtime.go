package provision

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const runtimeFile = "gaia-runtime.json"

// RuntimeCreds are stored in the instance data dir (mode 0600) so update can
// recreate the container without asking for the dashboard password again.
type RuntimeCreds struct {
	DashboardUser     string `json:"dashboardUser"`
	DashboardPassword string `json:"dashboardPassword"`
	DashboardSecret   string `json:"dashboardSecret"`
	SavedAt           string `json:"savedAt"`
}

func runtimePath(dataDir string) string {
	return filepath.Join(dataDir, runtimeFile)
}

func writeRuntime(dataDir string, user, pass, secret string) error {
	r := RuntimeCreds{
		DashboardUser:     user,
		DashboardPassword: pass,
		DashboardSecret:   secret,
		SavedAt:           time.Now().UTC().Format(time.RFC3339),
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(runtimePath(dataDir), b, 0o600)
}

func readRuntime(dataDir string) (*RuntimeCreds, error) {
	b, err := os.ReadFile(runtimePath(dataDir))
	if err != nil {
		return nil, err
	}
	var r RuntimeCreds
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	if r.DashboardUser == "" || r.DashboardPassword == "" {
		return nil, fmt.Errorf("gaia-runtime.json incomplete — re-run provision once to refresh credentials")
	}
	if r.DashboardSecret == "" {
		// generate on the fly ok - session cookies reset
		s, err := randomSecret()
		if err != nil {
			return nil, err
		}
		r.DashboardSecret = s
	}
	return &r, nil
}
