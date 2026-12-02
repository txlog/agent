package cmd

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	"github.com/fatih/color"
	"github.com/go-resty/resty/v2"
	"github.com/spf13/cobra"
)

var agentVersion = "0-dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show agent and server version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println()
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("📦 Txlog Agent:  %s\n", color.CyanString("v"+agentVersion))
		if serverVersion, err := api.Version(); err == nil {
			fmt.Printf("🖥️ Txlog Server: %s\n", color.CyanString("v"+serverVersion))
		} else {
			fmt.Printf("🖥️ Txlog Server: %s\n", color.YellowString("unknown"))
		}
		fmt.Println(strings.Repeat("=", 60))

		if latest := latestAgentVersion(); latest != "" {
			updateAvailable, err := updateAvailable(agentVersion, latest)
			if err == nil && updateAvailable {
				fmt.Println()
				color.Yellow("⚠  Update available!")
				fmt.Println("   Your version of Txlog Agent is out of date!")
				fmt.Printf("   Latest version: %s\n", color.GreenString(latest))
				fmt.Printf("   Current version: %s\n", color.RedString("v"+agentVersion))
				fmt.Println()
				if repositoryHasUpdate() {
					fmt.Printf("   Update: sudo dnf update txlog\n")
				} else {
					fmt.Printf("   Download: %s\n", color.CyanString("https://txlog.rda.run/agent/latest"))
				}
			} else if err == nil {
				fmt.Println()
				color.Green("✓ You are running the latest version!")
			}
		}

		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

// latestAgentVersion returns the latest released agent version, or "" when
// version checks are off or the release site cannot be reached.
func latestAgentVersion() string {
	if !checkVersion {
		return ""
	}
	response, err := resty.New().SetTimeout(30 * time.Second).R().Get("https://txlog.rda.run/agent/version")
	if err != nil || response.StatusCode() != 200 {
		return ""
	}
	return strings.TrimSpace(response.String())
}

func updateAvailable(currentStr, latestStr string) (bool, error) {
	current, err := semver.NewVersion(currentStr)
	if err != nil {
		return false, fmt.Errorf("invalid current version: %w", err)
	}
	latest, err := semver.NewVersion(latestStr)
	if err != nil {
		return false, fmt.Errorf("invalid latest version: %w", err)
	}
	return latest.GreaterThan(current), nil
}

// repositoryHasUpdate reports whether the txlog repository, refreshed and
// queried alone, offers an update to the txlog package.
func repositoryHasUpdate() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err := exec.CommandContext(ctx, "dnf", "check-update", "txlog", "--disablerepo=*", "--enablerepo=rpm.rda.run", "--refresh").Run()
	// check-update exits 100 when updates are available.
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	return ok && exitErr.ExitCode() == 100
}
