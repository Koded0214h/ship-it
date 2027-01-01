package cmd

import (
	"fmt"

	sshclient "github.com/Koded0214h/ship/internal/ssh"
	"github.com/Koded0214h/ship/internal/ui"
	"github.com/spf13/cobra"
)

var connectCmd = &cobra.Command{
	Use:     "connect",
	Short:   "Test and verify your server SSH connection",
	Example: `  ship connect   # check the SSH connection and host key`,
	RunE:    runConnect,
}

func runConnect(cmd *cobra.Command, args []string) error {
	cfg, _, err := loadValidConfig()
	if err != nil {
		return err
	}

	client, err := connect(cfg)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer client.Close()

	info, _ := ui.Spin("Looking around", func() (sshclient.ServerInfo, error) {
		return client.GetServerInfo(cmd.Context()), nil
	})
	fmt.Println(ui.Heading("Connected", cfg.Server.User+"@"+cfg.Server.Host))
	fmt.Println(ui.Detail(ui.Rows(
		[2]string{"OS", sanitize(info.OS)},
		[2]string{"Arch", sanitize(info.Arch)},
		[2]string{"Disk", sanitize(info.Disk)},
		[2]string{"Memory", sanitize(info.Memory)},
		[2]string{"Docker", ui.Check(info.Docker)},
		[2]string{"Compose", ui.Check(info.Compose)},
	)))

	if !info.Docker || !info.Compose {
		fmt.Println()
		fmt.Println(ui.WarningStyle.Render("⚠ Docker with Compose v2 must be installed and usable by this user before deploying."))
		fmt.Println(ui.MutedStyle.Render("  Ship does not install it: https://docs.docker.com/engine/install/"))
	}

	return nil
}
