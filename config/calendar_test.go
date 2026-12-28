package config

import (
	"strings"
	"testing"
)

func TestLoadVacationCredentials(t *testing.T) {
	for _, tc := range []struct {
		name     string
		username string
		password string
		wantErr  bool
	}{
		{"legacy", "", "", false},
		{"separate", "mailbox@other.example", "dav-app-password", false},
		{"missing password", "mailbox@other.example", "", true},
		{"missing username", "", "dav-app-password", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			validEnv(t)
			t.Setenv("VACATION_USERNAME", tc.username)
			t.Setenv("VACATION_PASSWORD", tc.password)
			cfg, err := Load()
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "VACATION_USERNAME and VACATION_PASSWORD") {
					t.Fatalf("expected credential pair validation, got %v", err)
				}
				if tc.password != "" && strings.Contains(err.Error(), tc.password) {
					t.Fatal("validation error exposed calendar password")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.VacationUsername != tc.username || cfg.VacationPassword != tc.password {
				t.Fatal("calendar credentials were not loaded")
			}
			if cfg.Username != "user" || cfg.Password != "pass" {
				t.Fatal("calendar credentials changed time service credentials")
			}
		})
	}
}
