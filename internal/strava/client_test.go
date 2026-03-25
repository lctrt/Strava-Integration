package strava

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := New("test-token")

	if client.AccessToken != "test-token" {
		t.Errorf("Expected access token 'test-token', got '%s'", client.AccessToken)
	}
	if client.BaseURL != "https://www.strava.com/api/v3" {
		t.Errorf("Expected base URL, got '%s'", client.BaseURL)
	}
}

func TestOAuthConfig(t *testing.T) {
	cfg := OAuthConfig{
		ClientID:     "12345",
		ClientSecret: "secret123",
		RedirectURI:  "http://localhost:8080/callback",
	}

	url := GetAuthorizationURL(cfg)

	if !contains(url, "client_id=12345") {
		t.Error("Expected URL to contain client_id")
	}
	if !contains(url, "response_type=code") {
		t.Error("Expected URL to contain response_type=code")
	}
	if !contains(url, "scope=activity:read_all") {
		t.Error("Expected URL to contain scope")
	}
	if !contains(url, "redirect_uri=") {
		t.Error("Expected URL to contain redirect_uri")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
