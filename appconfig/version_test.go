package appconfig

import (
	"fmt"
	"strings"
	"testing"
)

func TestVersionIsValid(t *testing.T) {
	tcs := []struct {
		name    string
		v       Version
		isValid bool
	}{
		{"empty ok", Version(""), false},
		{"digits and dots", Version("1.2.3"), true},
		{"with delimiter", Version("1.2.3~1.2.4"), false},
		{"letters invalid", Version("1.2a.3"), false},
		{"symbols invalid", Version("1.2.3-rc1"), false},
	}

	for _, tc := range tcs {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.v.IsValid(); got != tc.isValid {
				t.Fatalf("IsValid() = %v, want %v for %q", got, tc.isValid, tc.v)
			}
		})
	}
}

func TestDeviceVersionIsValid(t *testing.T) {
	const dev Device = "phone"

	fmt.Print(len(strings.SplitN(string("!"), string(VersionDelimiter), 2)))

	tcs := []struct {
		name      string
		dv        DeviceVersion
		ver       Version
		wantOK    bool
		wantError bool
	}{
		{
			name:      "invalid requested version triggers error",
			dv:        DeviceVersion{},
			ver:       Version("1.a"),
			wantError: true,
		},
		{
			name:   "no configured bound returns true",
			dv:     DeviceVersion{},
			ver:    Version("1.0.0"),
			wantOK: true,
		},
		{
			name:   "empty configured version returns false",
			dv:     DeviceVersion{dev: Version("")},
			ver:    Version("1.0.0"),
			wantOK: false,
		},
		{
			name:   "configured without delimiter returns false",
			dv:     DeviceVersion{dev: Version("1.2.3")},
			ver:    Version("1.0.0"),
			wantOK: false,
		},
		{
			name:   "version above lower bound fails first compare",
			dv:     DeviceVersion{dev: Version("1.2.3~1.2.5")},
			ver:    Version("1.3.0"),
			wantOK: false,
		},
		{
			name:   "version above upper bound fails second compare",
			dv:     DeviceVersion{dev: Version("1.2.3~1.2.5")},
			ver:    Version("1.2.11116"),
			wantOK: false,
		},
		{
			name:   "version within bounds returns true",
			dv:     DeviceVersion{dev: Version("1.2.3~1.2.5")},
			ver:    Version("1.2.3"),
			wantOK: true,
		},
		{
			name:   "version equal upper bound returns true",
			dv:     DeviceVersion{dev: Version("1.2.3~1.2.5")},
			ver:    Version("1.2.5"),
			wantOK: true,
		},
	}

	for _, tc := range tcs {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			ok, err := tc.dv.IsValid(dev, tc.ver)

			if tc.wantError {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if ok != tc.wantOK {
				t.Fatalf("IsValid() = %v, want %v", ok, tc.wantOK)
			}
		})
	}
}
