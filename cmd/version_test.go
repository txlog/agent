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
