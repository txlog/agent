package cmd

import (
	"testing"

	"github.com/txlog/agent/dnf"
)

func TestCompareTransactionItems(t *testing.T) {
	tests := []struct {
		name           string
		localPackages  []dnf.Package
		serverPackages []dnf.Package
		wantMissing    int
		wantExtra      int
	}{
		{
			name: "identical packages",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 0,
			wantExtra:   0,
		},
		{
			name: "missing package on server",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
				{Action: "Install", Name: "git", Version: "2.31", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 1,
			wantExtra:   0,
		},
		{
			name: "extra package on server",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
				{Action: "Install", Name: "git", Version: "2.31", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 0,
			wantExtra:   1,
		},
		{
			name: "different versions",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.1", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 1,
			wantExtra:   1,
		},
		{
			name:          "empty local",
			localPackages: []dnf.Package{},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 0,
			wantExtra:   1,
		},
		{
			name: "empty server",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{},
			wantMissing:    1,
			wantExtra:      0,
		},
		{
			name: "different actions",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{
				{Action: "Upgrade", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 1,
			wantExtra:   1,
		},
		{
			name: "different repositories",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "vim", Version: "8.2", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "epel"},
			},
			wantMissing: 1,
			wantExtra:   1,
		},
		{
			name: "same package different repos should be treated as different",
			localPackages: []dnf.Package{
				{Action: "Install", Name: "git", Version: "2.31", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
				{Action: "Install", Name: "git", Version: "2.31", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "epel"},
			},
			serverPackages: []dnf.Package{
				{Action: "Install", Name: "git", Version: "2.31", Release: "1.el8", Epoch: "", Arch: "x86_64", Repo: "appstream"},
			},
			wantMissing: 1,
			wantExtra:   0,
		},
		{
			name: "from repo is not compared",
			localPackages: []dnf.Package{
				{Action: "Removed", Name: "vim", Version: "8.2", Release: "1.el8", Arch: "x86_64", FromRepo: "System"},
			},
			serverPackages: []dnf.Package{
				{Action: "Removed", Name: "vim", Version: "8.2", Release: "1.el8", Arch: "x86_64"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			missing, extra := compareTransactionItems(tt.localPackages, tt.serverPackages)
			if len(missing) != tt.wantMissing {
				t.Errorf("compareTransactionItems() missing count = %d, want %d", len(missing), tt.wantMissing)
			}
			if len(extra) != tt.wantExtra {
				t.Errorf("compareTransactionItems() extra count = %d, want %d", len(extra), tt.wantExtra)
			}
		})
	}
}
