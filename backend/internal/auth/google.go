package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GoogleIdentity is the verified profile extracted from a Google ID token.
type GoogleIdentity struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
}

type googleTokenInfo struct {
	Aud           string `json:"aud"`
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	ExpiresIn     string `json:"expires_in"`
}

// VerifyGoogleIDToken validates a GIS credential against Google's tokeninfo endpoint.
func VerifyGoogleIDToken(clientID, rawToken string, client *http.Client) (GoogleIdentity, error) {
	clientID = strings.TrimSpace(clientID)
	rawToken = strings.TrimSpace(rawToken)
	if clientID == "" {
		return GoogleIdentity{}, fmt.Errorf("google oauth client id is not configured")
	}
	if rawToken == "" {
		return GoogleIdentity{}, fmt.Errorf("google id token is empty")
	}
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	endpoint := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(rawToken)
	resp, err := client.Get(endpoint)
	if err != nil {
		return GoogleIdentity{}, fmt.Errorf("verify google id token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return GoogleIdentity{}, fmt.Errorf("google id token rejected")
	}
	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return GoogleIdentity{}, fmt.Errorf("decode google tokeninfo: %w", err)
	}
	if info.Aud != clientID {
		return GoogleIdentity{}, fmt.Errorf("google id token audience mismatch")
	}
	if strings.TrimSpace(info.Sub) == "" || strings.TrimSpace(info.Email) == "" {
		return GoogleIdentity{}, fmt.Errorf("google id token missing subject or email")
	}
	verified := strings.EqualFold(info.EmailVerified, "true") || info.EmailVerified == "1"
	if !verified {
		return GoogleIdentity{}, fmt.Errorf("google email is not verified")
	}
	return GoogleIdentity{
		Subject:       strings.TrimSpace(info.Sub),
		Email:         strings.ToLower(strings.TrimSpace(info.Email)),
		EmailVerified: true,
		Name:          strings.TrimSpace(info.Name),
	}, nil
}
