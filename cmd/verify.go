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

type verificationResult struct {
	TotalLocalTransactions  int
	TotalServerTransactions int
	MissingOnServer         []int
	WithMissingItems        []int
	WithExtraItems          []int
	// Stored transactions whose items could not be compared.
	Unverified    []int
	FullyVerified int
}

func (r *verificationResult) ok() bool {
	return len(r.MissingOnServer) == 0 && len(r.WithMissingItems) == 0 && len(r.WithExtraItems) == 0 && len(r.Unverified) == 0
}

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify data integrity between local DNF history and server",
	Long: `
This command verifies that all local DNF transaction data has been properly
replicated to the server. It checks:
  - Transactions that exist locally but not on the server
  - Transaction items (packages) that may be missing or different on the server`,
	Run: func(cmd *cobra.Command, args []string) {
		h := identify()
		fmt.Fprintf(os.Stdout, "Verifying data integrity for %s\n", color.CyanString(h.Hostname))
		fmt.Fprintf(os.Stdout, "Machine ID: %s\n\n", color.CyanString(h.MachineID))

		result, err := verifyDataIntegrity(h)
		if err != nil {
			color.Red("Error during verification: %v", err)
			os.Exit(1)
		}

		printverificationResults(result)
		if !result.ok() {
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(verifyCmd)
}

func verifyDataIntegrity(h host.Identity) (*verificationResult, error) {
	result := &verificationResult{}

	fmt.Fprintf(os.Stdout, "Reading local transaction history...\n")
	entries, err := dnf.History()
	if err != nil {
		return nil, fmt.Errorf("error reading local transactions: %w", err)
	}
	result.TotalLocalTransactions = len(entries)
	fmt.Fprintf(os.Stdout, "Found %s local transactions\n", color.YellowString("%d", len(entries)))

	fmt.Fprintf(os.Stdout, "Retrieving server transactions...\n")
	onServer, err := api.SavedTransactions(h)
	if err != nil {
		return nil, fmt.Errorf("error retrieving server transactions: %w", err)
	}
	result.TotalServerTransactions = len(onServer)
	fmt.Fprintf(os.Stdout, "Found %s transactions on server\n\n", color.YellowString("%d", len(onServer)))

	fmt.Fprintf(os.Stdout, "Checking for missing transactions...\n")
	var stored []dnf.Entry
	for _, entry := range entries {
		if onServer[entry.ID] {
			stored = append(stored, entry)
			continue
		}
		result.MissingOnServer = append(result.MissingOnServer, entry.ID)
		color.Red("  ✗ Transaction #%d exists locally but not on server", entry.ID)
	}
	if len(result.MissingOnServer) == 0 {
		color.Green("  ✓ All local transactions exist on server")
	}
	fmt.Fprintln(os.Stdout)

	fmt.Fprintf(os.Stdout, "Verifying transaction items integrity...\n")
	for _, entry := range stored {
		id := entry.ID
		local, err := dnf.Info(entry)
		if err != nil {
			result.Unverified = append(result.Unverified, id)
			color.Red("  ✗ Could not get local details for transaction #%d: %v", id, err)
			continue
		}
		serverItems, err := api.TransactionItems(h, id)
		if err != nil {
			result.Unverified = append(result.Unverified, id)
			color.Red("  ✗ Could not get server details for transaction #%d: %v", id, err)
			continue
		}

		missing, extra := compareTransactionItems(local.Packages, serverItems)
		if len(missing) > 0 {
			result.WithMissingItems = append(result.WithMissingItems, id)
			color.Red("  ✗ Transaction #%d is missing %d package(s) on server", id, len(missing))
			for _, pkg := range missing {
				fmt.Fprintf(os.Stdout, "    - %s %s-%s.%s (%s)\n", pkg.Action, pkg.Name, pkg.Version, pkg.Arch, pkg.Repo)
			}
		}
		if len(extra) > 0 {
			result.WithExtraItems = append(result.WithExtraItems, id)
			color.Yellow("  ⚠ Transaction #%d has %d extra package(s) on server", id, len(extra))
			for _, pkg := range extra {
				fmt.Fprintf(os.Stdout, "    + %s %s-%s.%s (%s)\n", pkg.Action, pkg.Name, pkg.Version, pkg.Arch, pkg.Repo)
			}
		}
		if len(missing) == 0 && len(extra) == 0 {
			result.FullyVerified++
		}
	}

	if result.FullyVerified == len(stored) {
		color.Green("  ✓ All transaction items verified successfully")
	}
	fmt.Fprintln(os.Stdout)

	return result, nil
}

// compareTransactionItems returns the local packages the server lacks and
// the server packages missing locally.
func compareTransactionItems(localPackages, serverPackages []dnf.Package) (missing, extra []dnf.Package) {
	key := func(pkg dnf.Package) string {
		return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s", pkg.Action, pkg.Name, pkg.Version, pkg.Release, pkg.Epoch, pkg.Arch, pkg.Repo)
	}

	serverPkgs := make(map[string]bool, len(serverPackages))
	for _, pkg := range serverPackages {
		serverPkgs[key(pkg)] = true
	}
	localPkgs := make(map[string]bool, len(localPackages))
	for _, pkg := range localPackages {
		localPkgs[key(pkg)] = true
	}

	for _, pkg := range localPackages {
		if !serverPkgs[key(pkg)] {
			missing = append(missing, pkg)
		}
	}
	for _, pkg := range serverPackages {
		if !localPkgs[key(pkg)] {
			extra = append(extra, pkg)
		}
	}
	return missing, extra
}

func printverificationResults(result *verificationResult) {
	printCount := func(label string, count int, highlight func(string, ...any) string) {
		value := color.GreenString("0")
		if count > 0 {
			value = highlight("%d", count)
		}
		fmt.Fprintf(os.Stdout, "%-26s %s\n", label, value)
	}

	fmt.Fprintln(os.Stdout, strings.Repeat("=", 60))
	fmt.Fprintln(os.Stdout, "VERIFICATION SUMMARY")
	fmt.Fprintln(os.Stdout, strings.Repeat("=", 60))
	fmt.Fprintf(os.Stdout, "%-26s %s\n", "Total local transactions:", color.CyanString("%d", result.TotalLocalTransactions))
	fmt.Fprintf(os.Stdout, "%-26s %s\n", "Total server transactions:", color.CyanString("%d", result.TotalServerTransactions))
	fmt.Fprintf(os.Stdout, "%-26s %s\n", "Fully verified:", color.GreenString("%d", result.FullyVerified))
	fmt.Fprintln(os.Stdout, strings.Repeat("-", 60))

	printCount("Missing on server:", len(result.MissingOnServer), color.RedString)
	printCount("With missing items:", len(result.WithMissingItems), color.RedString)
	printCount("With extra items:", len(result.WithExtraItems), color.YellowString)
	printCount("Could not verify:", len(result.Unverified), color.RedString)

	fmt.Fprintln(os.Stdout, strings.Repeat("=", 60))

	if result.ok() {
		color.Green("\n✓ Data integrity verified successfully!")
		fmt.Fprintln(os.Stdout, "All local transactions and items are properly replicated on the server.")
	} else {
		color.Red("\n✗ Data integrity issues detected!")
		fmt.Fprintln(os.Stdout, "To fix these issues:")
		if len(result.MissingOnServer) > 0 {
			fmt.Fprintln(os.Stdout, "  • Run 'txlog build' to send the missing transactions")
		}
		// Items that differ are already stored, so a plain build would skip them.
		if len(result.WithMissingItems) > 0 || len(result.WithExtraItems) > 0 {
			fmt.Fprintln(os.Stdout, "  • Run 'txlog build --force' to overwrite the stored items")
			fmt.Fprintf(os.Stdout, "    (requires Txlog Server %s or later)\n", server.MinVersionReplace)
		}
		if len(result.Unverified) > 0 {
			fmt.Fprintln(os.Stdout, "  • Check the errors above and run 'txlog verify' again")
		}
	}
	fmt.Fprintln(os.Stdout)
}
