package strava

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

func GetAuthorizationURL(cfg OAuthConfig) string {
	return "https://www.strava.com/oauth/authorize?" +
		"client_id=" + cfg.ClientID +
		"&redirect_uri=" + url.QueryEscape(cfg.RedirectURI) +
		"&response_type=code" +
		"&scope=activity:read_all"
}

func ExchangeCode(cfg OAuthConfig, code string) (TokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", cfg.ClientID)
	data.Set("client_secret", cfg.ClientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")

	resp, err := http.Post("https://www.strava.com/oauth/token",
		"application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return TokenResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return TokenResponse{}, fmt.Errorf("strava oauth error: %s %s", resp.Status, body)
	}

	var token TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return TokenResponse{}, err
	}

	return token, nil
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int    `json:"expires_at"`
	AthleteID    int    `json:"athlete_id"`
}
