package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/txlog/agent/dnf"
	"github.com/txlog/agent/host"
	"github.com/txlog/agent/server"
)

var buildForce bool

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Compile transaction info",
	Long: `
This command compiles all transactions listed on 'dnf history'
command, and sends them to the server so they can be queried later.

By default only transactions the server does not have yet are sent. Use --force
to re-send every transaction and overwrite what is stored, which is how a host
recorded by an older agent is repaired without deleting its data.`,
	Run: func(cmd *cobra.Command, args []string) {
		h := identify()
		fmt.Fprintf(os.Stdout, "🔍 Compiling host identification for %s\n", color.CyanString(h.Hostname))
		fmt.Fprintf(os.Stdout, "   Machine ID: %s\n\n", color.CyanString(h.MachineID))

		fail := func(what string, err error, processed, sent int) {
			color.Red("✗ Error %s: %v", what, err)
			saveExecution(h, server.Execution{Details: err.Error(), Processed: processed, Sent: sent})
			os.Exit(1)
		}

		fmt.Fprintf(os.Stdout, "📥 Retrieving saved transactions...\n")
		saved, err := api.SavedTransactions(h)
		if err != nil {
			fail("retrieving saved transactions", err, 0, 0)
		}
		fmt.Fprintf(os.Stdout, "   Found %s saved transactions on server\n\n", color.YellowString("%d", len(saved)))

		force := buildForce
		if force {
			if err := api.RequireVersion(server.MinVersionReplace); err != nil {
				color.Yellow("⚠ Ignoring --force, the server cannot replace stored transactions: %v", err)
				force = false
			}
		}

		fmt.Fprintf(os.Stdout, "⚙️  Compiling transaction data...\n")
		processed, sent, err := sendTransactions(h, saved, force)
		if err != nil {
			fail("retrieving transactions", err, processed, sent)
		}
		saveExecution(h, server.Execution{Success: true, Processed: processed, Sent: sent})

		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, strings.Repeat("=", 60))
		if sent > 0 {
			color.Green("✓ Build completed successfully!")
		} else {
			color.Cyan("ℹ Build completed - all transactions already synced")
		}
		fmt.Fprintf(os.Stdout, "   Transactions processed: %s\n", color.CyanString("%d", processed))
		fmt.Fprintf(os.Stdout, "   Transactions sent:      %s\n", color.GreenString("%d", sent))
		fmt.Fprintln(os.Stdout, strings.Repeat("=", 60))
		fmt.Fprintln(os.Stdout)
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
	buildCmd.Flags().BoolVar(&buildForce, "force", false, "re-send every transaction, overwriting what is stored on the server")
}

// sendTransactions sends every transaction in the local history the server
// does not have, or every one of them when force is set. On error it returns
// the counts so far.
func sendTransactions(h host.Identity, saved map[int]bool, force bool) (processed, sent int, err error) {
	entries, err := dnf.History()
	if err != nil {
		return 0, 0, err
	}

	for _, entry := range entries {
		if !saved[entry.ID] || force {
			transaction, err := dnf.Info(entry)
			if err != nil {
				return processed, sent, err
			}
			if err := api.SendTransaction(h, transaction); err != nil {
				return processed, sent, err
			}

			sent++
			if saved[entry.ID] {
				color.Green("   ✓ Transaction #%d replaced successfully", entry.ID)
			} else {
				color.Green("   ✓ Transaction #%d sent successfully", entry.ID)
			}
		}
		processed++
	}
	return processed, sent, nil
}

// saveExecution reports e along with the operating system and, where the
// server supports it, whether the host needs a reboot.
func saveExecution(h host.Identity, e server.Execution) {
	e.AgentVersion = agentVersion
	if release, err := host.OSRelease(); err == nil {
		e.OS = release["PRETTY_NAME"]
	}
	if api.RequireVersion(server.MinVersionNeedsRestarting) == nil {
		if needsRestarting, reason, err := dnf.NeedsRestarting(); err == nil {
			e.NeedsRestarting, e.RestartingReason = &needsRestarting, reason
		} else {
			color.Yellow("⚠ Warning: could not tell whether a reboot is needed: %v", err)
		}
	}
	if err := api.SaveExecution(h, e); err != nil {
		color.Yellow("⚠ Warning: failed to save execution report: %v", err)
	}
}
