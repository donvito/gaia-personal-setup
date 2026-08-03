package wizard

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// PickFolder opens a native folder selection dialog and returns the absolute path.
// Empty string + nil error means the user cancelled.
func PickFolder() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return pickFolderMac()
	case "windows":
		return pickFolderWindows()
	default:
		return pickFolderLinux()
	}
}

func pickFolderMac() (string, error) {
	// osascript returns POSIX path; cancel throws error we map to empty
	script := `try
  set theFolder to choose folder with prompt "Choose a folder this assistant may access"
  return POSIX path of theFolder
on error number -128
  return ""
end try`
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		// some macOS versions still exit non-zero on cancel
		if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) == 0 && len(out) == 0 {
			return "", nil
		}
		return "", fmt.Errorf("folder picker: %w", err)
	}
	p := strings.TrimSpace(string(out))
	// osascript often returns trailing slash
	p = strings.TrimRight(p, "/")
	return p, nil
}

func pickFolderWindows() (string, error) {
	// PowerShell FolderBrowserDialog — works on Win10/11 with Desktop
	ps := `
Add-Type -AssemblyName System.Windows.Forms
$b = New-Object System.Windows.Forms.FolderBrowserDialog
$b.Description = 'Choose a folder this assistant may access'
$b.ShowNewFolderButton = $true
if ($b.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) {
  Write-Output $b.SelectedPath
}
`
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("folder picker: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func pickFolderLinux() (string, error) {
	// Prefer zenity, then kdialog
	if _, err := exec.LookPath("zenity"); err == nil {
		cmd := exec.Command("zenity", "--file-selection", "--directory", "--title=Choose a folder this assistant may access")
		out, err := cmd.Output()
		if err != nil {
			// cancel is exit 1
			if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
				return "", nil
			}
			return "", fmt.Errorf("folder picker: %w", err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	if _, err := exec.LookPath("kdialog"); err == nil {
		cmd := exec.Command("kdialog", "--getexistingdirectory", "$HOME", "--title", "Choose a folder this assistant may access")
		out, err := cmd.Output()
		if err != nil {
			return "", nil
		}
		return strings.TrimSpace(string(out)), nil
	}
	return "", fmt.Errorf("no folder picker available (install zenity or kdialog), or type the path")
}
