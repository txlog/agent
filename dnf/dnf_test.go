package dnf

import (
	"slices"
	"testing"
)

// TestParseHistory feeds parseHistory the real output of 'dnf history list',
// including the cases that used to break it: a two-digit altered count, an
// empty command line and status flags after the count.
func TestParseHistory(t *testing.T) {
	out := `ID     | Command line             | Date and time    | Action(s)      | Altered
-------------------------------------------------------------------------------
    79 | update                   | 2026-08-26 18:03 | I, U           |   24
    80 | -y up                    | 2026-08-30 09:54 | Upgrade        |   22
    81 |                          | 2026-08-30 19:03 | Install        |    4
    82 | install gnome-remote-des | 2026-08-30 19:04 | Install        |    1
    83 | upgrade                  | 2026-08-31 10:00 | Upgrade        | 1295 EE
`
	want := []Entry{
		{ID: 79, Actions: "I, U", Altered: "24"},
		{ID: 80, Actions: "Upgrade", Altered: "22"},
		{ID: 81, Actions: "Install", Altered: "4"},
		{ID: 82, Actions: "Install", Altered: "1"},
		{ID: 83, Actions: "Upgrade", Altered: "1295"},
	}
	if got := parseHistory(out); !slices.Equal(got, want) {
		t.Errorf("parseHistory:\n got %+v\nwant %+v", got, want)
	}
}

func TestParseAltered(t *testing.T) {
	tests := map[string]string{
		"   1   ":   "1",
		"  22   ":   "22",
		" 1295 EE ": "1295",
		"   1 >":    "1",
		"   2 ><":   "2",
		"   4 *":    "4",
		"   7 #":    "7",
		"":          "",
	}
	for input, want := range tests {
		if got := parseAltered(input); got != want {
			t.Errorf("parseAltered(%q) = %q, want %q", input, got, want)
		}
	}
}

// TestParseInfo uses an excerpt of a real interrupted transaction: dnf marks
// its items with "**" and they used to be dropped, leaving only the
// "Reason Change" lines, which were split into action "Reason" and a package
// named "Change kernel".
func TestParseInfo(t *testing.T) {
	out := `Transaction ID : 23
Begin time     : Tue 12 May 2026 03:14:26 PM -03
Begin rpmdb    : 7d6ead0ccf3d184b70d7b1a9ad4fd2cfb2ec6d1cd7e73d35926e615bbc508dee
End time       : Wed 31 Dec 1969 09:00:00 PM -03 (-1778609666 seconds)
End rpmdb      :
User           : System <unset>
Return-Code    : Failure: 1
Releasever     :
Command Line   : -y upgrade
Persistence    : Unknown
Comment        :
Packages Altered:
 ** Install       kernel-core-6.12.0-124.55.3.el10_1.x86_64                  @baseos
 ** Upgrade       libpng-2:1.6.40-8.el10_1.3.x86_64                          @baseos
 ** Upgraded      libpng-2:1.6.40-8.el10_1.2.x86_64                          @@System
    Reason Change kernel-core-6.12.0-124.31.1.el10_1.x86_64                  @baseos
 ** Removed       kernel-core-6.12.0-124.49.1.el10_1.x86_64                  @@System
    Install       vim-common-2:9.1.083-6.el10_1.4.x86_64                     @appstream
Scriptlet output:
   1 Job for zabbix-proxy.service canceled.
`
	d, err := parseInfo(out)
	if err != nil {
		t.Fatalf("parseInfo: %v", err)
	}

	want := []Package{
		{Action: "Install", Name: "kernel-core", Version: "6.12.0", Release: "124.55.3.el10_1", Arch: "x86_64", Repo: "baseos"},
		{Action: "Upgrade", Name: "libpng", Version: "1.6.40", Release: "8.el10_1.3", Epoch: "2", Arch: "x86_64", Repo: "baseos"},
		{Action: "Upgraded", Name: "libpng", Version: "1.6.40", Release: "8.el10_1.2", Epoch: "2", Arch: "x86_64", FromRepo: "System"},
		{Action: "Reason Change", Name: "kernel-core", Version: "6.12.0", Release: "124.31.1.el10_1", Arch: "x86_64", Repo: "baseos"},
		{Action: "Removed", Name: "kernel-core", Version: "6.12.0", Release: "124.49.1.el10_1", Arch: "x86_64", FromRepo: "System"},
		{Action: "Install", Name: "vim-common", Version: "9.1.083", Release: "6.el10_1.4", Epoch: "2", Arch: "x86_64", Repo: "appstream"},
	}
	if !slices.Equal(d.Packages, want) {
		t.Errorf("packages:\n got %+v\nwant %+v", d.Packages, want)
	}
	if d.ReturnCode != "Failure: 1" {
		t.Errorf("return code: got %q", d.ReturnCode)
	}
	if d.CommandLine != "-y upgrade" {
		t.Errorf("command line: got %q", d.CommandLine)
	}
	if d.BeginTime == "" || d.EndTime == "" {
		t.Errorf("times not parsed: begin %q, end %q", d.BeginTime, d.EndTime)
	}
	if len(d.ScriptletOutput) != 1 || d.ScriptletOutput[0] != "1 Job for zabbix-proxy.service canceled." {
		t.Errorf("scriptlet output: got %q", d.ScriptletOutput)
	}
}

// TestSplitNEVRA covers the shapes dnf produces, including the truncated ones
// that hit the function's early returns.
func TestSplitNEVRA(t *testing.T) {
	tests := []struct {
		nevra                                  string
		name, version, release, epoch, archStr string
	}{
		{nevra: "bash-5.1.8-9.el9.x86_64", name: "bash", version: "5.1.8", release: "9.el9", archStr: "x86_64"},
		{nevra: "grub2-common-1:2.06-95.el9.noarch", name: "grub2-common", version: "2.06", release: "95.el9", epoch: "1", archStr: "noarch"},
		{nevra: "kernel-core-5.14.0-570.12.1.el9_6.x86_64", name: "kernel-core", version: "5.14.0", release: "570.12.1.el9_6", archStr: "x86_64"},
		{nevra: "python3-dnf-4.14.0-9.el9.noarch.rpm", name: "python3-dnf", version: "4.14.0", release: "9.el9", archStr: "noarch"},
		{nevra: "some-package", name: "some-package"},
		{nevra: "package.x86_64", name: "package", archStr: "x86_64"},
		{nevra: "package-1.el9.noarch", name: "package", release: "1.el9", archStr: "noarch"},
	}

	for _, tt := range tests {
		t.Run(tt.nevra, func(t *testing.T) {
			name, version, release, epoch, arch := splitNEVRA(tt.nevra)
			for _, f := range []struct{ field, got, want string }{
				{"name", name, tt.name},
				{"version", version, tt.version},
				{"release", release, tt.release},
				{"epoch", epoch, tt.epoch},
				{"arch", arch, tt.archStr},
			} {
				if f.got != f.want {
					t.Errorf("%s = %q, want %q", f.field, f.got, f.want)
				}
			}
		})
	}
}
