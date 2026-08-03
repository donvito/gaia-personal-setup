package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/donvitocodes/gaia-setup-personal/internal/config"
	"github.com/donvitocodes/gaia-setup-personal/internal/dockerx"
	"github.com/donvitocodes/gaia-setup-personal/internal/provision"
	"github.com/donvitocodes/gaia-setup-personal/internal/wizard"
	"github.com/spf13/cobra"
)

var (
	flagHome      string
	flagUI        string
	flagTemplates string
	version       = "0.2.0"
)

func main() {
	// Double-click / no-args: open the setup wizard (non-technical default).
	if len(os.Args) == 1 {
		os.Args = append(os.Args, "wizard")
	}

	root := &cobra.Command{
		Use:   "gaia-setup-personal",
		Short: "GAIA Personal AI Assistant setup (donvitocodes.com)",
		Long: `GAIA Personal Setup lets you run one or more private AI Assistants on your computer.

Double-click the app (or run with no arguments) to open the setup wizard.
Advanced users can still use CLI commands: doctor, list, update, etc.

Branding: https://donvitocodes.com
Powered by open-source Hermes Agent (Nous Research). Not an official Nous product.`,
		SilenceUsage:  true,
		SilenceErrors: true, // main prints "Error:" once (avoids duplicate lines on Windows consoles)
	}
	root.PersistentFlags().StringVar(&flagHome, "home", "", "data home (default ~/GAIA-Personal)")
	root.PersistentFlags().StringVar(&flagTemplates, "templates", "", "path to templates/")

	root.AddCommand(
		cmdVersion(), cmdDoctor(), cmdInit(), cmdWizard(), cmdProvision(),
		cmdList(), cmdStart(), cmdStop(), cmdDestroy(), cmdOpen(), cmdFolders(),
		cmdUpdate(), cmdBackups(),
	)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		// Keep double-click window open long enough to read the error.
		if len(os.Args) >= 2 && os.Args[1] == "wizard" {
			waitEnter()
		}
		os.Exit(1)
	}
}

func resolveHome() (string, error) {
	if flagHome != "" {
		return flagHome, nil
	}
	return config.Home()
}

func cmdVersion() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("gaia-setup-personal %s (%s)\n", version, config.PlatformLabel())
		},
	}
}

func cmdDoctor() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check Docker and environment",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			fmt.Println("GAIA Personal — doctor")
			fmt.Printf("  platform:     %s\n", config.PlatformLabel())
			fmt.Printf("  version:      %s\n", version)
			fmt.Printf("  GAIA_HOME:    %s\n", home)
			fmt.Printf("  hermes image: %s\n", config.HermesImage())
			if err := dockerx.Available(); err != nil {
				fmt.Printf("  docker:       FAIL — %v\n", err)
				return err
			}
			fmt.Printf("  docker:       OK (server %s)\n", dockerx.Version())
			ui := wizard.FindUI(flagUI)
			if ui == "" {
				fmt.Println("  wizard UI:    missing")
			} else {
				fmt.Printf("  wizard UI:    %s\n", ui)
			}
			fmt.Println("\nOK — ready")
			return nil
		},
	}
}

func cmdInit() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create GAIA Personal home folder",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			if err := config.EnsureHome(home); err != nil {
				return err
			}
			fmt.Printf("Initialized %s\n", home)
			fmt.Printf("  instances → %s/instances\n", home)
			fmt.Printf("  manifest  → %s/instances.json\n", home)
			return nil
		},
	}
}

func cmdWizard() *cobra.Command {
	var addr string
	c := &cobra.Command{
		Use:   "wizard",
		Short: "Open setup UI (default http://127.0.0.1:8788)",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			if err := config.EnsureHome(home); err != nil {
				return err
			}
			ui := wizard.FindUI(flagUI)
			if ui == "" {
				return fmt.Errorf("setup page not found (ui/wizard.html). Re-install GAIA Personal Setup from donvitocodes.com")
			}
			listenAddr, err := wizard.NormalizeAddr(addr)
			if err != nil {
				return err
			}
			url := wizard.BaseURL(listenAddr)
			openURL := url + "/"

			// Second double-click / already-running instance: reopen browser instead of failing.
			if wizard.ProbeExisting(listenAddr) {
				fmt.Println("GAIA Personal AI Assistant")
				fmt.Println("Brand: https://donvitocodes.com")
				fmt.Println()
				fmt.Println("Setup is already running.")
				fmt.Println("Opening:", openURL)
				fmt.Println("Create new setup:", url+"/setup")
				fmt.Println()
				fmt.Println("You can close this window. Keep the other GAIA Personal window open.")
				_ = openBrowser(openURL)
				waitEnter()
				return nil
			}

			dash := wizard.FindDashboard("")
			tpl := wizard.FindTemplates(flagTemplates)
			srv := &wizard.Server{Addr: listenAddr, UIFile: ui, DashboardFile: dash, TemplatesRoot: tpl, Home: home}
			ln, err := srv.Listen()
			if err != nil {
				if errors.Is(err, wizard.ErrAlreadyRunning) {
					// Race: another instance bound the port between probe and listen.
					fmt.Println("GAIA Personal AI Assistant")
					fmt.Println("Setup is already running — opening", openURL)
					_ = openBrowser(openURL)
					waitEnter()
					return nil
				}
				return err
			}
			fmt.Println("GAIA Personal AI Assistant")
			fmt.Println("Brand: https://donvitocodes.com")
			fmt.Println()
			fmt.Println("Dashboard (manage):", openURL)
			fmt.Println("Create new setup:  ", url+"/setup")
			fmt.Println()
			fmt.Println("Keep this window open while you use the pages.")
			fmt.Println("Close this window when you are finished.")
			fmt.Println()
			go func() {
				time.Sleep(400 * time.Millisecond)
				_ = openBrowser(openURL)
			}()
			return srv.Serve(ln)
		},
	}
	c.Flags().StringVar(&addr, "addr", "127.0.0.1:8788", "loopback address")
	c.Flags().StringVar(&flagUI, "ui", "", "path to wizard.html")
	return c
}

func waitEnter() {
	fmt.Fprintln(os.Stderr, "\nPress Enter to close…")
	_, _ = fmt.Scanln()
}

func cmdProvision() *cobra.Command {
	var (
		from, id, name, apiKey, botToken, dashUser, dashPass, channel, provider, ownerEmail string
		folders                                                                            []string
		folderRW                                                                           bool
		skipPull, dryRun                                                                   bool
	)
	c := &cobra.Command{
		Use:   "provision",
		Short: "Create an assistant (Docker container + data dir + folder mounts)",
		Long: `Examples:
  gaia-setup-personal provision --from wizard.json
  gaia-setup-personal provision --id work --name "Work" --openrouter-key sk-... \
    --dashboard-pass 'longpassword1' \
    --folder ~/Documents/Projects:ro \
    --folder ~/Downloads:rw`,
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			var req *provision.Request
			if from != "" {
				req, err = provision.LoadRequestFile(from)
				if err != nil {
					return err
				}
			} else {
				req = &provision.Request{}
			}
			if id != "" {
				req.ID = id
			}
			if name != "" {
				req.AssistantName = name
			}
			if apiKey != "" {
				req.APIKey = apiKey
			}
			if botToken != "" {
				req.BotToken = botToken
			}
			if dashUser != "" {
				req.DashboardUser = dashUser
			}
			if dashPass != "" {
				req.DashboardPassword = dashPass
			}
			if channel != "" {
				req.Channel = channel
			}
			if provider != "" {
				req.Provider = provider
			}
			if ownerEmail != "" {
				req.OwnerEmail = ownerEmail
			}
			// CLI folders: path or path:ro / path:rw
			for _, f := range folders {
				fm, err := parseFolderFlag(f, !folderRW)
				if err != nil {
					return err
				}
				req.Folders = append(req.Folders, fm)
			}
			req.SkipPull = skipPull
			req.DryRun = dryRun

			tpl := wizard.FindTemplates(flagTemplates)
			res, err := provision.Run(home, req, tpl)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(res)
		},
	}
	c.Flags().StringVar(&from, "from", "", "wizard JSON file")
	c.Flags().StringVar(&id, "id", "", "instance id")
	c.Flags().StringVar(&name, "name", "", "assistant name")
	c.Flags().StringVar(&apiKey, "openrouter-key", "", "LLM API key")
	c.Flags().StringVar(&botToken, "telegram-token", "", "bot token")
	c.Flags().StringVar(&dashUser, "dashboard-user", "admin", "dashboard user")
	c.Flags().StringVar(&dashPass, "dashboard-pass", "", "dashboard password")
	c.Flags().StringVar(&channel, "channel", "telegram", "telegram|discord|both")
	c.Flags().StringVar(&provider, "provider", "openrouter", "provider")
	c.Flags().StringVar(&ownerEmail, "email", "", "owner email")
	c.Flags().StringArrayVar(&folders, "folder", nil, "host folder to mount (repeatable). Optional :ro or :rw suffix")
	c.Flags().BoolVar(&folderRW, "folder-rw-default", false, "if set, --folder without :ro/:rw defaults to read-write (default is read-only)")
	c.Flags().BoolVar(&skipPull, "skip-pull", false, "skip docker pull")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "write files only")
	return c
}

func parseFolderFlag(s string, defaultRO bool) (config.FolderMount, error) {
	s = strings.TrimSpace(s)
	ro := defaultRO
	path := s
	if i := strings.LastIndex(s, ":"); i > 1 {
		// avoid Windows C:\ confusion — only treat trailing :ro/:rw
		suf := strings.ToLower(s[i+1:])
		if suf == "ro" || suf == "rw" {
			path = s[:i]
			ro = suf == "ro"
		}
	}
	return config.FolderMount{HostPath: path, ReadOnly: ro}, nil
}

func cmdList() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List assistants on this computer",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			man, err := config.LoadManifest(home)
			if err != nil {
				return err
			}
			if len(man.Instances) == 0 {
				fmt.Println("No assistants yet. Run: gaia-setup-personal wizard")
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tDASHBOARD\tFOLDERS\tRUNNING")
			for _, inst := range man.Instances {
				running := "no"
				if ok, _ := dockerx.ContainerRunning(inst.Container); ok {
					running = "yes"
				}
				fmt.Fprintf(w, "%s	%s	%s	%d	%s\n",
					inst.ID, inst.Name, config.DashboardURL(inst.ID, inst.DashboardPort), len(inst.Folders), running)
			}
			return w.Flush()
		},
	}
}

func cmdFolders() *cobra.Command {
	return &cobra.Command{
		Use:   "folders <id>",
		Short: "Show folder mounts for an assistant",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return withInstance(args[0], func(inst *config.Instance) error {
				if len(inst.Folders) == 0 {
					fmt.Println("No extra folders mounted (only private /opt/data).")
					return nil
				}
				w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
				fmt.Fprintln(w, "LABEL\tHOST\tCONTAINER\tMODE")
				for _, f := range inst.Folders {
					mode := "rw"
					if f.ReadOnly {
						mode = "ro"
					}
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", f.Label, f.HostPath, f.ContainerPath, mode)
				}
				return w.Flush()
			})
		},
	}
}

func cmdStart() *cobra.Command {
	return &cobra.Command{
		Use:   "start <id>",
		Args:  cobra.ExactArgs(1),
		Short: "Start assistant container",
		RunE: func(cmd *cobra.Command, args []string) error {
			return withInstance(args[0], func(inst *config.Instance) error {
				return dockerx.Start(inst.Container)
			})
		},
	}
}

func cmdStop() *cobra.Command {
	return &cobra.Command{
		Use:   "stop <id>",
		Args:  cobra.ExactArgs(1),
		Short: "Stop assistant container",
		RunE: func(cmd *cobra.Command, args []string) error {
			return withInstance(args[0], func(inst *config.Instance) error {
				return dockerx.Stop(inst.Container)
			})
		},
	}
}

func cmdDestroy() *cobra.Command {
	var deleteData bool
	c := &cobra.Command{
		Use:   "destroy <id>",
		Args:  cobra.ExactArgs(1),
		Short: "Remove assistant container",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			if err := provision.Destroy(home, args[0], deleteData); err != nil {
				return err
			}
			fmt.Printf("Removed %q (deleteData=%v)\n", args[0], deleteData)
			return nil
		},
	}
	c.Flags().BoolVar(&deleteData, "delete-data", false, "also delete instance data directory")
	return c
}

func cmdOpen() *cobra.Command {
	return &cobra.Command{
		Use:   "open <id>",
		Args:  cobra.ExactArgs(1),
		Short: "Open dashboard in browser",
		RunE: func(cmd *cobra.Command, args []string) error {
			return withInstance(args[0], func(inst *config.Instance) error {
				url := config.DashboardURL(inst.ID, inst.DashboardPort)
				fmt.Println(url)
				return openBrowser(url)
			})
		},
	}
}

func cmdUpdate() *cobra.Command {
	var (
		skipPull     bool
		noBackup     bool
		backupMounts bool
		dryRun       bool
		image        string
		dashUser     string
		dashPass     string
	)
	c := &cobra.Command{
		Use:   "update [id]",
		Short: "Upgrade Hermes engine (backup → pull image → recreate container)",
		Long: `Upgrade one assistant or all assistants.

Before recreate, GAIA automatically backs up:
  - instance private data (~/GAIA-Personal/instances/<id>)  [always]
  - instances.json snapshot                               [always]
  - mounts.json (list of user folder paths)               [always]
  - optional full copy of user folder files               [--backup-mounts]

If gaia-runtime.json is missing (older installs), update recovers dashboard
auth from the running container, or you can pass --dashboard-pass once.

Examples:
  gaia-setup-personal update
  gaia-setup-personal update work
  gaia-setup-personal update --image nousresearch/hermes-agent:v1.2.3
  gaia-setup-personal update --backup-mounts
  gaia-setup-personal update hermione2 --dashboard-pass 'your-pass'
  GAIA_HERMES_IMAGE=nousresearch/hermes-agent:v1.2.3 gaia-setup-personal update`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			opt := provision.UpdateOptions{
				SkipPull:          skipPull,
				NoBackup:          noBackup,
				BackupMountFiles:  backupMounts,
				DryRun:            dryRun,
				Image:             image,
				DashboardUser:     dashUser,
				DashboardPassword: dashPass,
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if len(args) == 1 {
				res, err := provision.UpdateOne(home, args[0], opt)
				if res != nil {
					_ = enc.Encode(res)
				}
				return err
			}
			results, err := provision.UpdateAll(home, opt)
			_ = enc.Encode(results)
			return err
		},
	}
	c.Flags().BoolVar(&skipPull, "skip-pull", false, "do not docker pull")
	c.Flags().BoolVar(&noBackup, "no-backup", false, "skip backup (not recommended)")
	c.Flags().BoolVar(&backupMounts, "backup-mounts", false, "also copy user folder mount files into backup (can be large/slow)")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "print plan only")
	c.Flags().StringVar(&image, "image", "", "Hermes image (default GAIA_HERMES_IMAGE or :latest)")
	c.Flags().StringVar(&dashUser, "dashboard-user", "", "dashboard username override (default admin / stored)")
	c.Flags().StringVar(&dashPass, "dashboard-pass", "", "dashboard password if gaia-runtime.json missing and container gone")
	return c
}

func cmdBackups() *cobra.Command {
	return &cobra.Command{
		Use:   "backups [id]",
		Short: "List local upgrade backups under ~/GAIA-Personal/backups",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := resolveHome()
			if err != nil {
				return err
			}
			root := filepath.Join(home, "backups")
			if len(args) == 1 {
				root = filepath.Join(root, config.Slugify(args[0]))
			}
			entries, err := os.ReadDir(root)
			if err != nil {
				if os.IsNotExist(err) {
					fmt.Println("No backups yet.")
					return nil
				}
				return err
			}
			if len(entries) == 0 {
				fmt.Println("No backups yet.")
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "PATH")
			for _, e := range entries {
				fmt.Fprintln(w, filepath.Join(root, e.Name()))
			}
			return w.Flush()
		},
	}
}

func withInstance(id string, fn func(*config.Instance) error) error {
	home, err := resolveHome()
	if err != nil {
		return err
	}
	man, err := config.LoadManifest(home)
	if err != nil {
		return err
	}
	inst := man.Get(config.Slugify(id))
	if inst == nil {
		return fmt.Errorf("unknown assistant %q — run list", id)
	}
	return fn(inst)
}

func openBrowser(url string) error {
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
