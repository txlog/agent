package host

import "testing"

func TestParseOSRelease(t *testing.T) {
	release := parseOSRelease(`# this is a comment
NAME="Rocky Linux"

VERSION_ID="9.6"
PRETTY_NAME="Rocky Linux 9.6 (Blue Onyx)"
ID=rocky
ANSI_COLOR='0;32'
CPE_NAME="cpe:/o:rocky:rocky:9::baseos"
malformed line without separator
`)

	want := map[string]string{
		"NAME":        "Rocky Linux",
		"VERSION_ID":  "9.6",
		"PRETTY_NAME": "Rocky Linux 9.6 (Blue Onyx)",
		"ID":          "rocky",
		"ANSI_COLOR":  "0;32",
		"CPE_NAME":    "cpe:/o:rocky:rocky:9::baseos",
	}
	for key, expected := range want {
		if got := release[key]; got != expected {
			t.Errorf("%s = %q, want %q", key, got, expected)
		}
	}
	if len(release) != len(want) {
		t.Errorf("got %d fields, want %d: %q", len(release), len(want), release)
	}
}
