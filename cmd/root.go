package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"

	"github.com/Koded0214h/ship/internal/config"
	"github.com/Koded0214h/ship/internal/ui"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "ship",
	Short:   "Deploy your app to your own VPS with one command, with or without AI",
	Version: version,
	Long:    "Ship\nDeploy to your own VPS with one command.",
	Args:    cobra.NoArgs,
	RunE:    runRoot,
	// Errors are printed once by Execute; usage text would bury them.
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	// "go install" builds have no ldflags; take the version from the module.
	if version == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
			rootCmd.Version = info.Main.Version
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		stop() // a second Ctrl+C exits immediately
	}()

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		message := err.Error()
		if errors.Is(err, huh.ErrUserAborted) {
			message = "Cancelled."
		}
		fmt.Fprintln(os.Stderr, ui.ErrorStyle.Render(message))
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(connectCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(configCmd)
}

// runRoot greets a person at a terminal; scripts still get the help text.
func runRoot(cmd *cobra.Command, args []string) error {
	if !ui.Interactive() {
		return cmd.Help()
	}
	dir, _ := os.Getwd()
	if home, err := os.UserHomeDir(); err == nil && (dir == home || strings.HasPrefix(dir, home+string(os.PathSeparator))) {
		dir = "~" + strings.TrimPrefix(dir, home)
	}
	screen := ui.Welcome{
		Version: cmd.Version,
		Dir:     dir,
		Status:  ui.MutedStyle.Render("not set up yet"),
		Next:    [2]string{"ship init", "detect your project and pick a server"},
		Tips: [][2]string{
			{"ship deploy --dry-run", "see the exact files"},
			{"ship deploy", "build and start it"},
			{"ship status", "see the containers"},
			{"ship logs", "follow the output"},
			{"ship doctor", "find problems"},
			{"ship --help", "everything else"},
		},
	}
	if cfg, err := config.Load(); err == nil {
		screen.Status = sanitize(cfg.App.Name) + ui.MutedStyle.Render(" → "+sanitize(cfg.Server.Host))
		screen.Next = [2]string{"ship deploy", "you'll see the plan before anything changes"}
	}
	fmt.Println(screen.Render(ui.Width()))
	return nil
}
