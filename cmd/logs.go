package cmd

import (
	"fmt"
	"os"
	"strings"

	sshclient "github.com/Koded0214h/ship/internal/ssh"
	"github.com/Koded0214h/ship/internal/ui"
	"github.com/spf13/cobra"
)

var logOptions struct {
	tail     int
	service  string
	noFollow bool
	build    bool
}

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Stream logs from your deployed application",
	Example: `  ship logs
  ship logs --service app --tail 500 --no-follow
  ship logs --build      # output of the last image build`,
	RunE: runLogs,
}

var statusCmd = &cobra.Command{
	Use:     "status",
	Short:   "Show the containers of your deployed application",
	Example: `  ship status    # show the app's containers`,
	RunE:    runStatus,
}

func init() {
	logsCmd.Flags().IntVar(&logOptions.tail, "tail", 100, "number of lines to show from the end")
	logsCmd.Flags().StringVar(&logOptions.service, "service", "", "only this service, for example app or nginx")
	logsCmd.Flags().BoolVar(&logOptions.noFollow, "no-follow", false, "print and exit")
	logsCmd.Flags().BoolVar(&logOptions.build, "build", false, "show the output of the last image build")
}

// inAppDir builds a command that runs in the app's directory on the server. The
// app name has been validated and is quoted as well.
func inAppDir(app, command string) string {
	return `cd "$HOME"/ship/` + sshclient.Quote(app) + " && " + command
}

func logsCommand(tail int, service string, follow, build bool) (string, error) {
	if tail < 0 {
		return "", fmt.Errorf("--tail must not be negative")
	}
	if build {
		return fmt.Sprintf("tail -n %d deploy.log", tail), nil
	}
	cmd := fmt.Sprintf("docker compose -f docker-compose.yml logs --tail=%d", tail)
	if follow {
		cmd += " -f"
	}
	if service != "" {
		cmd += " -- " + sshclient.Quote(service)
	}
	return cmd, nil
}

func runLogs(cmd *cobra.Command, args []string) error {
	command, err := logsCommand(logOptions.tail, logOptions.service, !logOptions.noFollow, logOptions.build)
	if err != nil {
		return err
	}
	return streamFromApp(cmd, command)
}

func runStatus(cmd *cobra.Command, args []string) error {
	if !ui.Interactive() {
		return streamFromApp(cmd, "docker compose -f docker-compose.yml ps -a")
	}
	cfg, _, err := loadValidConfig()
	if err != nil {
		return err
	}
	client, err := connect(cfg)
	if err != nil {
		return fmt.Errorf("SSH connect: %w", err)
	}
	defer client.Close()

	out, err := ui.Spin("Checking containers", func() (string, error) {
		return client.Output(cmd.Context(), inAppDir(cfg.App.Name,
			`docker compose -f docker-compose.yml ps -a --format '{{.Service}}\t{{.State}}\t{{.Status}}\t{{.Ports}}'`))
	})
	if err != nil {
		return fmt.Errorf("reading containers (is %s deployed?): %w", cfg.App.Name, err)
	}
	fmt.Println(ui.Heading(cfg.App.Name, cfg.Server.Host))
	fmt.Println(containerTable(out))
	return nil
}

// containerTable lines up "service, state, status, ports" rows and marks the
// services that are not running.
func containerTable(out string) string {
	var rows [][2]string
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(sanitize(line), "\t")
		if len(fields) < 3 {
			continue
		}
		about := ui.Check(fields[1] == "running") + " " + fields[2]
		if len(fields) > 3 && fields[3] != "" {
			about += ui.MutedStyle.Render("  " + fields[3])
		}
		rows = append(rows, [2]string{fields[0], about})
	}
	if len(rows) == 0 {
		return ui.Detail("no containers yet — run 'ship deploy'")
	}
	return ui.Detail(ui.Rows(rows...))
}

func streamFromApp(cmd *cobra.Command, command string) error {
	cfg, _, err := loadValidConfig()
	if err != nil {
		return err
	}
	client, err := connect(cfg)
	if err != nil {
		return fmt.Errorf("SSH connect: %w", err)
	}
	defer client.Close()

	err = client.Stream(cmd.Context(), inAppDir(cfg.App.Name, command), os.Stdout)
	if cmd.Context().Err() != nil {
		return nil // stopped by the user
	}
	return err
}
