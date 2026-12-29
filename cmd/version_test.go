package cmd

import "testing"

func TestUpdateAvailable(t *testing.T) {
	tests := []struct {
		name         string
		current      string
		latest       string
		expectUpdate bool
		expectError  bool
	}{
		{name: "update available", current: "1.9.0", latest: "v1.9.1", expectUpdate: true},
		{name: "same version", current: "1.9.1", latest: "v1.9.1"},
		{name: "current is newer", current: "1.9.2", latest: "v1.9.1"},
		{name: "current is a newer dev build", current: "1.10.0-dev", latest: "v1.9.1"},
		{name: "latest without v prefix", current: "1.9.0", latest: "1.9.1", expectUpdate: true},
		{name: "semver to calver", current: "1.21.0", latest: "v26.12.0", expectUpdate: true},
		{name: "calver new year", current: "26.12.1", latest: "v27.01.0", expectUpdate: true},
		{name: "calver month 09 to 10", current: "27.09.1", latest: "v27.10.0", expectUpdate: true},
		{name: "calver same version", current: "27.01.0", latest: "v27.01.0"},
		{name: "invalid version", current: "invalid", latest: "v1.9.1", expectError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update, err := updateAvailable(tt.current, tt.latest)
			if (err != nil) != tt.expectError {
				t.Fatalf("updateAvailable() error = %v, expectError %v", err, tt.expectError)
			}
			if update != tt.expectUpdate {
				t.Errorf("updateAvailable() = %v, want %v", update, tt.expectUpdate)
			}
		})
	}
}
