package app

import "testing"

func TestIsNewerCarRelease(t *testing.T) {
	tests := []struct {
		name       string
		localVer   string
		localCode  int
		remoteVer  string
		remoteCode int
		want       bool
	}{
		{"higher semver", "0.1.11", 179, "v0.1.12-n7", 180, true},
		{"same semver higher code", "0.1.11", 179, "v0.1.11-n7", 180, true},
		{"same semver equal code", "0.1.11", 179, "v0.1.11-n7", 179, false},
		{"same semver lower code", "0.1.11", 179, "v0.1.11-n7", 178, false},
		{"older semver", "0.1.12", 180, "v0.1.11-n7", 999, false},
		{"same semver unknown remote code", "0.1.11", 179, "v0.1.11-n7", 0, false},
		{"major bump", "0.1.11", 179, "v0.2.0", 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isNewerCarRelease(tc.localVer, tc.localCode, tc.remoteVer, tc.remoteCode); got != tc.want {
				t.Fatalf("isNewerCarRelease(%q,%d,%q,%d) = %v, want %v", tc.localVer, tc.localCode, tc.remoteVer, tc.remoteCode, got, tc.want)
			}
		})
	}
}
