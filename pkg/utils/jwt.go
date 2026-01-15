package utils

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// JWTClaims represents the claims in a JWT token
type JWTClaims struct {
	ClientID string    `json:"client_id"`
	Scopes   []string  `json:"scopes"`
	Channel  string    `json:"channel"`
	FlowID   string    `json:"flow_id"`
	SenderID string    `json:"senderid"`
	Subject  string    `json:"sub"`
	Issuer   string    `json:"iss"`
	Exp      int64     `json:"exp"`
	Iat      int64     `json:"iat"`
	Ext      ExtClaims `json:"ext"`
}

// ExtClaims represents custom claims in the ext field
type ExtClaims struct {
	ClientID string   `json:"client_id"`
	Scopes   []string `json:"scopes"`
	Channel  string   `json:"channel"`
	FlowID   string   `json:"flow_id"`
	SenderID string   `json:"senderid"`
}

// ParseJWTClaims extracts claims from a JWT without verification
// Note: For production, use proper JWT verification with the public key
func ParseJWTClaims(tokenString string) (*JWTClaims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}

	// Decode payload (second part)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("failed to decode token payload")
	}

	var claims JWTClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, errors.New("failed to parse token claims")
	}

	return &claims, nil
}

// ExtractBearerToken extracts the token from "Bearer <token>" format
func ExtractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header is required")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", errors.New("invalid authorization header format")
	}

	return parts[1], nil
}
