package provision

import (
	"fmt"
	"os"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/backup"
	"github.com/donvitocodes/gaia-setup-personal/internal/config"
	"github.com/donvitocodes/gaia-setup-personal/internal/dockerx"
)

// UpdateOptions controls engine upgrade behaviour.
type UpdateOptions struct {
	SkipPull bool
	// BackupMountFiles copies user-selected host folders into the backup (can be large; default false).
	// Instance private data is always backed up unless NoBackup.
	BackupMountFiles bool
	// NoBackup skips all backups (not recommended).
	NoBackup bool
	// DryRun only reports what would happen.
	DryRun bool
	// Image overrides config.HermesImage() when non-empty.
	Image string
	// DashboardUser/Password override when gaia-runtime.json is missing.
	DashboardUser     string
	DashboardPassword string
}

// UpdateResult is one assistant upgrade outcome.
type UpdateResult struct {
	ID           string         `json:"id"`
	OK           bool           `json:"ok"`
	Message      string         `json:"message"`
	Image        string         `json:"image,omitempty"`
	BackupPath   string         `json:"backupPath,omitempty"`
	DashboardURL string         `json:"dashboardUrl,omitempty"`
	BackupNotes  []string       `json:"backupNotes,omitempty"`
	Error        string         `json:"error,omitempty"`
	Backup       *backup.Result `json:"backup,omitempty"`
}

// UpdateOne backs up, pulls image, recreates container from manifest + runtime creds.
func UpdateOne(home string, id string, opt UpdateOptions) (*UpdateResult, error) {
	id = config.Slugify(id)
	man, err := config.LoadManifest(home)
	if err != nil {
		return nil, err
	}
	inst := man.Get(id)
	if inst == nil {
		return nil, fmt.Errorf("unknown assistant %q — run list", id)
	}

	res := &UpdateResult{ID: id}
	image := opt.Image
	if image == "" {
		image = config.HermesImage()
	}
	res.Image = image

	if opt.DryRun {
		res.OK = true
		res.Message = fmt.Sprintf("dry-run: would backup, pull %s, recreate %s", image, inst.Container)
		res.DashboardURL = fmt.Sprintf("http://127.0.0.1:%d", inst.DashboardPort)
		return res, nil
	}

	// Backup first
	if !opt.NoBackup {
		br, err := backup.BackupInstance(home, *inst, backup.Options{
			IncludeMountFiles: opt.BackupMountFiles,
		})
		if err != nil {
			return nil, fmt.Errorf("backup failed (upgrade aborted): %w", err)
		}
		res.Backup = br
		res.BackupPath = br.Path
		res.BackupNotes = br.Notes
	}

	if err := dockerx.Available(); err != nil {
		return nil, err
	}

	if !opt.SkipPull {
		if err := dockerx.Pull(image); err != nil {
			return nil, fmt.Errorf("pull image: %w", err)
		}
	}

	rt, err := resolveRuntime(inst.Container, inst.DataDir, inst.DashboardUser, opt.DashboardUser, opt.DashboardPassword)
	if err != nil {
		return nil, fmt.Errorf("cannot recreate %s: %w", id, err)
	}

	// Re-validate mounts still exist
	folders := make([]config.FolderMount, 0, len(inst.Folders))
	for _, f := range inst.Folders {
		nf, err := config.NormalizeMount(f)
		if err != nil {
			return nil, fmt.Errorf("folder mount %q invalid on update: %w", f.HostPath, err)
		}
		folders = append(folders, nf)
	}
	inst.Folders = folders

	cname := inst.Container
	if cname == "" {
		cname = config.ContainerName(inst.ID)
		inst.Container = cname
	}

	if ok, _ := dockerx.ContainerExists(cname); ok {
		_ = dockerx.RemoveContainer(cname, true)
	}

	if err := startContainer(*inst, image, rt); err != nil {
		return nil, err
	}

	inst.Image = image
	// preserve CreatedAt; touch via manifest UpdatedAt
	man.Upsert(*inst)
	if err := config.SaveManifest(home, man); err != nil {
		return nil, err
	}

	// stamp meta
	_ = os.WriteFile(
		// best-effort
		inst.DataDir+"/.gaia-last-update",
		[]byte(time.Now().UTC().Format(time.RFC3339)+"\n"+image+"\n"),
		0o644,
	)

	res.OK = true
	res.Message = "updated"
	res.DashboardURL = fmt.Sprintf("http://127.0.0.1:%d", inst.DashboardPort)
	return res, nil
}

// UpdateAll upgrades every instance in the manifest.
func UpdateAll(home string, opt UpdateOptions) ([]UpdateResult, error) {
	man, err := config.LoadManifest(home)
	if err != nil {
		return nil, err
	}
	if len(man.Instances) == 0 {
		return nil, fmt.Errorf("no assistants installed")
	}
	out := make([]UpdateResult, 0, len(man.Instances))
	var firstErr error
	for _, inst := range man.Instances {
		r, err := UpdateOne(home, inst.ID, opt)
		if err != nil {
			ur := UpdateResult{ID: inst.ID, OK: false, Error: err.Error(), Message: "failed"}
			out = append(out, ur)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		out = append(out, *r)
	}
	return out, firstErr
}

func startContainer(inst config.Instance, image string, rt *RuntimeCreds) error {
	args := []string{
		"run", "-d",
		"--name", inst.Container,
		"--restart", "unless-stopped",
		"--memory", "2g",
		"-v", inst.DataDir + ":/opt/data",
	}
	for _, f := range inst.Folders {
		args = append(args, "-v", f.DockerVolumeArg())
	}
	args = append(args,
		"-p", fmt.Sprintf("127.0.0.1:%d:9119", inst.DashboardPort),
		"-p", fmt.Sprintf("127.0.0.1:%d:8642", inst.APIPort),
		"-e", "HERMES_DASHBOARD=1",
		"-e", "HERMES_DASHBOARD_BASIC_AUTH_USERNAME="+rt.DashboardUser,
		"-e", "HERMES_DASHBOARD_BASIC_AUTH_PASSWORD="+rt.DashboardPassword,
		"-e", "HERMES_DASHBOARD_BASIC_AUTH_SECRET="+rt.DashboardSecret,
		image,
		"gateway", "run",
	)
	_, err := dockerx.Run(args...)
	return err
}
