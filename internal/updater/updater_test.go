package updater

import "testing"

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		latest  string
		current string
		want    bool
	}{
		{"0.1.2", "0.1.1", true},
		{"v1.0.0", "0.9.9", true},
		{"0.1.1", "0.1.1", false},
		{"0.1.0", "0.2.0", false},
		{"0.1.0", "dev", true},
		{"", "0.1.0", false},
	}

	for _, tc := range tests {
		if got := isNewerVersion(tc.latest, tc.current); got != tc.want {
			t.Errorf("isNewerVersion(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestValidateDownloadURL(t *testing.T) {
	valid := []string{
		"https://github.com/mibrahimzia/bitnet-runner/releases/download/v0.1.1/bitnet-runner-windows-amd64-setup.exe",
		"https://objects.githubusercontent.com/github-production-release-asset-123/asset",
	}
	for _, u := range valid {
		if err := validateDownloadURL(u); err != nil {
			t.Errorf("expected %q to be valid, got error: %v", u, err)
		}
	}

	invalid := []string{
		"http://github.com/mibrahimzia/bitnet-runner/releases/latest",
		"https://evil.example.com/payload.exe",
		"file:///tmp/payload.exe",
	}
	for _, u := range invalid {
		if err := validateDownloadURL(u); err == nil {
			t.Errorf("expected %q to be rejected", u)
		}
	}
}
