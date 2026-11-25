package jira

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/config"
)

func TestAuthHeader(t *testing.T) {
	const email = "person@example.test"
	encoded := basicAuth("Person@example.test", "dummy-secret")
	for _, tt := range []struct {
		name, mode, token, want string
	}{
		{"auto encoded basic", "auto", encoded, "Basic " + encoded},
		{"empty mode encoded basic", "", encoded, "Basic " + encoded},
		{"explicit basic encoded", "basic", encoded, "Basic " + encoded},
		{"explicit basic raw", "basic", "dummy-secret", "Basic " + basicAuth(email, "dummy-secret")},
		{"auto raw bearer", "auto", "dummy-secret", "Bearer dummy-secret"},
		{"explicit bearer encoded", "bearer", encoded, "Bearer " + encoded},
		{"different email", "auto", basicAuth("other@example.test", "dummy-secret"), "Bearer " + basicAuth("other@example.test", "dummy-secret")},
		{"empty password", "auto", basicAuth(email, ""), "Bearer " + basicAuth(email, "")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(&config.Config{JiraEmail: email, JiraAPIToken: tt.token, JiraAuthType: tt.mode})
			if got := client.authHeader().Get("Authorization"); got != tt.want {
				t.Fatalf("Authorization = %q, want %q", got, tt.want)
			}
		})
	}
}
