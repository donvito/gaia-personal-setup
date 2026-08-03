package dockerx

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func Available() error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker CLI not found in PATH — install Docker Desktop, then re-run doctor")
	}
	cmd := exec.Command("docker", "info")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("docker daemon not reachable: %s — start Docker Desktop", msg)
	}
	return nil
}

func Run(args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		if out != "" {
			msg = out + "\n" + msg
		}
		return out, fmt.Errorf("docker %s: %s", strings.Join(args, " "), msg)
	}
	return out, nil
}

func Pull(image string) error {
	_, err := Run("pull", image)
	return err
}

func ContainerRunning(name string) (bool, error) {
	out, err := Run("inspect", "-f", "{{.State.Running}}", name)
	if err != nil {
		return false, nil
	}
	return strings.TrimSpace(out) == "true", nil
}

func ContainerExists(name string) (bool, error) {
	_, err := Run("inspect", name)
	if err != nil {
		return false, nil
	}
	return true, nil
}

func RemoveContainer(name string, force bool) error {
	args := []string{"rm"}
	if force {
		args = append(args, "-f")
	}
	args = append(args, name)
	_, err := Run(args...)
	return err
}

func Stop(name string) error {
	_, err := Run("stop", name)
	return err
}

func Start(name string) error {
	_, err := Run("start", name)
	return err
}

func Version() string {
	out, err := Run("version", "--format", "{{.Server.Version}}")
	if err != nil {
		return "unknown"
	}
	return out
}

// ContainerEnv returns env key=value pairs from a container (exists or not running ok).
func ContainerEnv(name string) (map[string]string, error) {
	out, err := Run("inspect", "-f", `{{range .Config.Env}}{{println .}}{{end}}`, name)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		m[k] = v
	}
	return m, nil
}
