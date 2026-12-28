package scheduler

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/audioinj/time-automation/config"
)

func TestCalendarCredentials(t *testing.T) {
	for _, tc := range []struct {
		name             string
		username         string
		vacationUsername string
		vacationPassword string
		useAuth          bool
		wantUsername     string
		wantPassword     string
	}{
		{"legacy short username", "user", "", "", true, "user@example.com", "time-password"},
		{"legacy email username", "user@example.com", "", "", true, "user@example.com", "time-password"},
		{"separate DAV credentials", "time-user", "mailbox@other.example", "dav-app-password", true, "mailbox@other.example", "dav-app-password"},
		{"public calendar", "time-user", "mailbox@other.example", "dav-app-password", false, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				username, password, ok := r.BasicAuth()
				if ok != tc.useAuth || username != tc.wantUsername || password != tc.wantPassword {
					t.Error("unexpected calendar Authorization header")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer srv.Close()
			s := New(config.Config{
				Domain:           "example.com",
				Username:         tc.username,
				Password:         "time-password",
				VacationUsername: tc.vacationUsername,
				VacationPassword: tc.vacationPassword,
			}, nil, nil, nil)
			_, err := s.fetchCalendarRemote(t.Context(), srv.URL, filepath.Join(t.TempDir(), "calendar.ics"), tc.useAuth)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
