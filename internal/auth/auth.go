// Package auth provides authentication middleware for RelayHub connections.
package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/relayhub/relayhub/internal/config"
	"github.com/relayhub/relayhub/internal/session"
)

// Authenticator validates incoming connections and extracts identity information.
type Authenticator struct {
	cfg config.AuthConfig
}

// NewAuthenticator creates a new Authenticator with the given configuration.
func NewAuthenticator(cfg config.AuthConfig) *Authenticator {
	return &Authenticator{cfg: cfg}
}

// Authenticate validates the request and returns an Identity if authentication succeeds.
// Returns nil identity and nil error when auth is disabled.
func (a *Authenticator) Authenticate(r *http.Request) (*session.Identity, error) {
	if !a.cfg.Enabled || a.cfg.Method == "none" {
		return &session.Identity{Subject: "anonymous"}, nil
	}

	switch a.cfg.Method {
	case "jwt":
		return a.authenticateJWT(r)
	case "apikey":
		return a.authenticateAPIKey(r)
	default:
		return nil, errors.New("unsupported auth method: " + a.cfg.Method)
	}
}

// authenticateJWT validates a JWT token from the request.
// Token can be provided as:
//   - Query parameter: ?token=<jwt>
//   - Authorization header: Bearer <jwt>
func (a *Authenticator) authenticateJWT(r *http.Request) (*session.Identity, error) {
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		auth := r.Header.Get("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			tokenStr = strings.TrimPrefix(auth, "Bearer ")
		}
	}

	if tokenStr == "" {
		return nil, errors.New("missing JWT token")
	}

	// Parse and validate the token
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); ok {
			return []byte(a.cfg.JWT.Secret), nil
		}
		return nil, errors.New("unexpected signing method")
	},
		jwt.WithIssuer(a.cfg.JWT.Issuer),
		jwt.WithAudience(a.cfg.JWT.Audience),
		jwt.WithValidMethods([]string{"HS256", "HS384", "HS512"}),
	)

	if err != nil {
		slog.Debug("JWT validation failed", "error", err)
		return nil, errors.New("invalid JWT token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid JWT claims")
	}

	identity := &session.Identity{
		Claims: make(map[string]string),
	}

	if sub, ok := claims["sub"].(string); ok {
		identity.Subject = sub
	}
	if name, ok := claims["name"].(string); ok {
		identity.Name = name
	}

	// Extract additional string claims
	for k, v := range claims {
		if s, ok := v.(string); ok && k != "sub" && k != "name" {
			identity.Claims[k] = s
		}
	}

	return identity, nil
}

// authenticateAPIKey validates an API key from the request header.
func (a *Authenticator) authenticateAPIKey(r *http.Request) (*session.Identity, error) {
	key := r.Header.Get("X-API-Key")
	if key == "" {
		key = r.URL.Query().Get("apikey")
	}

	if key == "" {
		return nil, errors.New("missing API key")
	}

	for _, ak := range a.cfg.APIKeys {
		if ak.Key == key {
			return &session.Identity{
				Subject: ak.Identity,
				Name:    ak.Identity,
			}, nil
		}
	}

	return nil, errors.New("invalid API key")
}
