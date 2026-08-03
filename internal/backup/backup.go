package backup

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
)

const (
	BackupsDir     = "backups"
	DefaultMaxBytes = 5 * 1024 * 1024 * 1024 // 5 GiB soft limit for mount file copies
)

type Options struct {
	// IncludeMountFiles copies user folder mounts into the backup (can be large).
	IncludeMountFiles bool
	// MaxMountBytes skips mount file copy when estimated size exceeds this (0 = DefaultMaxBytes).
	MaxMountBytes int64
}

type Result struct {
	ID        string    `json:"id"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"createdAt"`
	DataOK    bool      `json:"dataOk"`
	MountsOK  bool      `json:"mountsOk"`
	Manifest  bool      `json:"manifest"`
	Notes     []string  `json:"notes,omitempty"`
	Bytes     int64     `json:"bytesApprox"`
}

func Root(home string) string {
	return filepath.Join(home, BackupsDir)
}

// BackupInstance snapshots instance data (+ optional mount files) before upgrade.
func BackupInstance(home string, inst config.Instance, opt Options) (*Result, error) {
	if opt.MaxMountBytes <= 0 {
		opt.MaxMountBytes = DefaultMaxBytes
	}
	ts := time.Now().UTC().Format("20060102-150405")
	dest := filepath.Join(Root(home), inst.ID, ts)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return nil, err
	}

	res := &Result{
		ID:        inst.ID,
		Path:      dest,
		CreatedAt: time.Now().UTC(),
		Notes:     []string{},
	}

	// 1) Instance data dir (Hermes /opt/data) — always
	dataSrc := inst.DataDir
	if dataSrc == "" {
		dataSrc = config.CustomerDir(home, inst.ID)
	}
	dataDst := filepath.Join(dest, "instance-data")
	if st, err := os.Stat(dataSrc); err == nil && st.IsDir() {
		n, err := copyDir(dataSrc, dataDst)
		if err != nil {
			return res, fmt.Errorf("backup instance data: %w", err)
		}
		res.DataOK = true
		res.Bytes += n
	} else {
		res.Notes = append(res.Notes, "instance data dir missing — skipped")
	}

	// 2) Manifest snapshot
	manSrc := config.ManifestPath(home)
	if b, err := os.ReadFile(manSrc); err == nil {
		_ = os.WriteFile(filepath.Join(dest, "instances.json"), b, 0o600)
		res.Manifest = true
	}

	// 3) Instance record
	meta, _ := json.MarshalIndent(inst, "", "  ")
	_ = os.WriteFile(filepath.Join(dest, "instance.json"), meta, 0o600)

	// 4) Mount inventory always; file copy optional
	mountList := make([]map[string]any, 0, len(inst.Folders))
	for _, f := range inst.Folders {
		entry := map[string]any{
			"label":         f.Label,
			"hostPath":      f.HostPath,
			"containerPath": f.ContainerPath,
			"readOnly":      f.ReadOnly,
		}
		// only size when we might copy — walking huge trees is slow
		if opt.IncludeMountFiles {
			if sz, err := dirSize(f.HostPath); err == nil {
				entry["bytesApprox"] = sz
			}
		}
		mountList = append(mountList, entry)
	}
	mb, _ := json.MarshalIndent(mountList, "", "  ")
	_ = os.WriteFile(filepath.Join(dest, "mounts.json"), mb, 0o600)

	if opt.IncludeMountFiles && len(inst.Folders) > 0 {
		var total int64
		for _, f := range inst.Folders {
			if sz, err := dirSize(f.HostPath); err == nil {
				total += sz
			}
		}
		if total > opt.MaxMountBytes {
			res.Notes = append(res.Notes, fmt.Sprintf(
				"skipped mount file copy: ~%d MB exceeds limit %d MB (instance data still backed up)",
				total/1024/1024, opt.MaxMountBytes/1024/1024,
			))
		} else {
			mountsRoot := filepath.Join(dest, "mounts")
			_ = os.MkdirAll(mountsRoot, 0o755)
			allOK := true
			for _, f := range inst.Folders {
				label := f.Label
				if label == "" {
					label = filepath.Base(f.HostPath)
				}
				label = config.Slugify(label)
				dst := filepath.Join(mountsRoot, label)
				n, err := copyDir(f.HostPath, dst)
				if err != nil {
					allOK = false
					res.Notes = append(res.Notes, fmt.Sprintf("mount %s: %v", f.HostPath, err))
					continue
				}
				res.Bytes += n
			}
			res.MountsOK = allOK
		}
	} else if len(inst.Folders) > 0 {
		res.Notes = append(res.Notes, "mount paths recorded in mounts.json (file copy disabled)")
	}

	readme := fmt.Sprintf(`# GAIA backup — %s

Created: %s
Instance: %s
This folder was created automatically before an upgrade.

## Contents
- instance-data/  — Hermes private data (/opt/data)
- instance.json   — ports, folders, image
- instances.json  — full manifest snapshot
- mounts.json     — list of user folder mounts
- mounts/         — optional copy of user folders

Restore is manual: stop container, replace instance-data, run update/recreate.
`, inst.ID, res.CreatedAt.Format(time.RFC3339), inst.Name)
	_ = os.WriteFile(filepath.Join(dest, "README.md"), []byte(readme), 0o644)

	return res, nil
}

func dirSize(root string) (int64, error) {
	var total int64
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip unreadable
		}
		if info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total, err
}

func copyDir(src, dst string) (int64, error) {
	var written int64
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil // skip sockets/devices
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		n, err := copyFile(path, target, info.Mode())
		written += n
		return err
	})
	return written, err
}

func copyFile(src, dst string, mode os.FileMode) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return 0, err
	}
	defer out.Close()
	return io.Copy(out, in)
}
