package main

import (
	"builder/installer"
	"testing"
)

func TestValidateOS(t *testing.T) {
	tests := []struct {
		vendor  string
		wantErr string
	}{
		{vendor: "debian"},
		{vendor: "ubuntu"},
		{vendor: "alpine", wantErr: "unsupported OS: alpine"},
		{vendor: "fedora", wantErr: "unsupported OS: fedora"},
		{vendor: "", wantErr: "unsupported OS: "},
	}
	for _, tt := range tests {
		t.Run(tt.vendor, func(t *testing.T) {
			err := validateOS(&installer.OsInfo{Vendor: tt.vendor})
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("got error %v, want %q", err, tt.wantErr)
			}
		})
	}
}
