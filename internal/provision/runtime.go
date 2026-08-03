package provision

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/dockerx"
)

const runtimeFile = "gaia-runtime.json"

// RuntimeCreds are stored in the instance data dir (mode 0600) so update can
// recreate the container without asking for the dashboard password again.
type RuntimeCreds struct {
	DashboardUser     string `json:"dashboardUser"`
	DashboardPassword string `json:"dashboardPassword"`
	DashboardSecret   string `json:"dashboardSecret"`
	SavedAt           string `json:"savedAt"`
	Source            string `json:"source,omitempty"`
}

func runtimePath(dataDir string) string {
	return filepath.Join(dataDir, runtimeFile)
}

func writeRuntime(dataDir string, user, pass, secret string) error {
	return writeRuntimeSource(dataDir, user, pass, secret, "provision")
}

func writeRuntimeSource(dataDir string, user, pass, secret, source string) error {
	r := RuntimeCreds{
		DashboardUser:     user,
		DashboardPassword: pass,
		DashboardSecret:   secret,
		SavedAt:           time.Now().UTC().Format(time.RFC3339),
		Source:            source,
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
		s, err := randomSecret()
		if err != nil {
			return nil, err
		}
		r.DashboardSecret = s
	}
	return &r, nil
}

// resolveRuntime loads dashboard auth for recreate:
// 1) override flags
// 2) gaia-runtime.json
// 3) live/stopped container env (older installs)
// then writes gaia-runtime.json for next time when recovered.
func resolveRuntime(instContainer, dataDir, dashboardUser, overrideUser, overridePass string) (*RuntimeCreds, error) {
	if overridePass != "" {
		user := overrideUser
		if user == "" {
			user = dashboardUser
		}
		if user == "" {
			user = "admin"
		}
		secret, err := randomSecret()
		if err != nil {
			return nil, err
		}
		rt := &RuntimeCreds{
			DashboardUser:     user,
			DashboardPassword: overridePass,
			DashboardSecret:   secret,
			Source:            "override",
		}
		_ = writeRuntimeSource(dataDir, rt.DashboardUser, rt.DashboardPassword, rt.DashboardSecret, rt.Source)
		return rt, nil
	}

	if rt, err := readRuntime(dataDir); err == nil {
		return rt, nil
	}

	// Recover from existing container env (pre-runtime installs)
	if ok, _ := dockerx.ContainerExists(instContainer); ok {
		env, err := dockerx.ContainerEnv(instContainer)
		if err == nil {
			user := env["HERMES_DASHBOARD_BASIC_AUTH_USERNAME"]
			pass := env["HERMES_DASHBOARD_BASIC_AUTH_PASSWORD"]
			secret := env["HERMES_DASHBOARD_BASIC_AUTH_SECRET"]
			if user == "" {
				user = dashboardUser
			}
			if user == "" {
				user = "admin"
			}
			if pass != "" {
				if secret == "" {
					s, err := randomSecret()
					if err != nil {
						return nil, err
					}
					secret = s
				}
				rt := &RuntimeCreds{
					DashboardUser:     user,
					DashboardPassword: pass,
					DashboardSecret:   secret,
					Source:            "container-env",
				}
				_ = writeRuntimeSource(dataDir, rt.DashboardUser, rt.DashboardPassword, rt.DashboardSecret, rt.Source)
				return rt, nil
			}
		}
	}

	return nil, fmt.Errorf("missing gaia-runtime.json and could not recover dashboard password from container — pass --dashboard-pass once")
}
