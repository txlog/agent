// Package dnf reads the transaction history of dnf.
package dnf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/itlightning/dateparse"
)

// Entry is one line of 'dnf history list'.
type Entry struct {
	ID      int
	Actions string
	Altered string
}

// Transaction is an Entry with what 'dnf history info' reports about it.
type Transaction struct {
	Entry
	BeginTime       string
	EndTime         string
	User            string
	ReturnCode      string
	Releasever      string
	CommandLine     string
	Comment         string
	Packages        []Package
	ScriptletOutput []string
}

// Package is one item of a transaction. Its JSON form is the one the txlog
// server stores.
type Package struct {
	Action   string `json:"action"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Release  string `json:"release"`
	Epoch    string `json:"epoch"`
	Arch     string `json:"arch"`
	Repo     string `json:"repo"`
	FromRepo string `json:"from_repo,omitempty"`
}

var (
	reHistoryLine      = regexp.MustCompile(`^\s*(\d+)\s*\|.*?\|.*?\|\s*(.*?)\s*\|\s*(.*?)\s*$`)
	reTransactionField = regexp.MustCompile(`^(.+?)\s*:\s*(.+)$`)
	// Dnf prefixes the items of a transaction that did not finish cleanly with
	// "**"; their rpm changes may still have happened (dnf.rpm.log shows them),
	// so they are kept. "Reason Change" is the only action made of two words.
	// "@@repo" is the repository the package came from, "@repo" the one it was
	// installed from.
	rePackageLine = regexp.MustCompile(`^\s*(?:\*\*\s+)?(Reason Change|\w+)\s+(\S+)\s+(@@?)(\S+)\s*$`)
)

// command runs dnf in the C locale: its output is parsed by its English
// labels and dates.
func command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "dnf", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	return cmd
}

func run(args ...string) (string, error) {
	out, err := command(context.Background(), args...).Output()
	return string(out), err
}

// History lists the transactions in the history, oldest first.
func History() ([]Entry, error) {
	out, err := run("history", "--reverse", "list")
	if err != nil {
		return nil, err
	}
	return parseHistory(out), nil
}

func parseHistory(out string) []Entry {
	var entries []Entry
	for line := range strings.SplitSeq(out, "\n") {
		matches := reHistoryLine.FindStringSubmatch(line)
		if matches == nil {
			continue
		}
		id, _ := strconv.Atoi(matches[1])
		entries = append(entries, Entry{ID: id, Actions: matches[2], Altered: parseAltered(matches[3])})
	}
	return entries
}

// parseAltered extracts the package count from the Altered column. Dnf
// appends status flags to it ("1295 EE", "2 ><"), which describe the
// transaction rather than the count.
func parseAltered(field string) string {
	return strings.TrimSpace(strings.TrimRight(strings.TrimSpace(field), "><*#E"))
}

func Info(entry Entry) (Transaction, error) {
	out, err := run("history", "info", strconv.Itoa(entry.ID))
	if err != nil {
		return Transaction{}, err
	}
	transaction, err := parseInfo(out)
	transaction.Entry = entry
	return transaction, err
}

func parseInfo(out string) (Transaction, error) {
	var transaction Transaction
	for line := range strings.SplitSeq(out, "\n") {
		if matches := rePackageLine.FindStringSubmatch(line); matches != nil {
			name, version, release, epoch, arch := splitNEVRA(matches[2])
			pkg := Package{Action: matches[1], Name: name, Version: version, Release: release, Epoch: epoch, Arch: arch}
			if matches[3] == "@@" {
				pkg.FromRepo = matches[4]
			} else {
				pkg.Repo = matches[4]
			}
			transaction.Packages = append(transaction.Packages, pkg)
		} else if strings.HasPrefix(line, "  ") {
			transaction.ScriptletOutput = append(transaction.ScriptletOutput, strings.TrimSpace(line))
		} else if matches := reTransactionField.FindStringSubmatch(line); matches != nil {
			value := strings.TrimSpace(matches[2])
			var err error
			switch strings.TrimSpace(matches[1]) {
			case "Begin time":
				transaction.BeginTime, err = rfc3339(value)
			case "End time":
				// Dnf follows the end time with the duration: "... (12 seconds)".
				transaction.EndTime, err = rfc3339(strings.Split(value, " (")[0])
			case "User":
				transaction.User = value
			case "Return-Code":
				transaction.ReturnCode = value
			case "Releasever":
				transaction.Releasever = value
			case "Command Line":
				transaction.CommandLine = value
			case "Comment":
				transaction.Comment = value
			}
			if err != nil {
				return Transaction{}, err
			}
		}
	}
	return transaction, nil
}

// rfc3339 converts one of the date formats dnf prints to RFC 3339.
func rfc3339(date string) (string, error) {
	t, err := dateparse.ParseLocal(date)
	if err != nil {
		return "", err
	}
	return t.Format(time.RFC3339), nil
}

// splitNEVRA splits "name-[epoch:]version-release.arch[.rpm]" into its parts.
// Missing parts are returned empty.
func splitNEVRA(nevra string) (name, version, release, epoch, arch string) {
	nevra = strings.TrimSuffix(nevra, ".rpm")

	archIndex := strings.LastIndex(nevra, ".")
	if archIndex == -1 {
		return nevra, "", "", "", ""
	}
	arch = nevra[archIndex+1:]

	relIndex := strings.LastIndex(nevra[:archIndex], "-")
	if relIndex == -1 {
		return nevra[:archIndex], "", "", "", arch
	}
	release = nevra[relIndex+1 : archIndex]

	verIndex := strings.LastIndex(nevra[:relIndex], "-")
	if verIndex == -1 {
		return nevra[:relIndex], "", release, "", arch
	}
	version = nevra[verIndex+1 : relIndex]
	name = nevra[:verIndex]

	if epochIndex := strings.Index(version, ":"); epochIndex != -1 {
		epoch, version = version[:epochIndex], version[epochIndex+1:]
	}
	return
}

// NeedsRestarting asks 'needs-restarting -r' whether the host needs a reboot,
// and returns its output as the reason. The answer is read from the output:
// the exit status is 1 both when a reboot is needed and when the plugin is
// missing.
func NeedsRestarting() (bool, string, error) {
	out, _ := command(context.Background(), "needs-restarting", "-r").CombinedOutput()
	output := string(out)
	switch {
	case strings.Contains(output, "Reboot is required"):
		return true, output, nil
	case strings.Contains(output, "Reboot should not be necessary"):
		return false, output, nil
	}
	return false, "", fmt.Errorf("needs-restarting gave no answer: %s", strings.TrimSpace(output))
}

// UpdateAvailableFrom reports whether repo, refreshed and queried alone,
// offers an update to pkg.
func UpdateAvailableFrom(repo, pkg string) bool {
	validInput := regexp.MustCompile(`^[a-zA-Z0-9_\-\./]+$`)
	if !validInput.MatchString(repo) {
		return false
	}
	if !validInput.MatchString(pkg) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	err := command(ctx, "check-update", pkg, "--disablerepo=*", "--enablerepo="+repo, "--refresh").Run()
	// check-update exits 100 when updates are available.
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	return ok && exitErr.ExitCode() == 100
}
