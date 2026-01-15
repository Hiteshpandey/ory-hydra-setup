package model

// TokenRequest represents the incoming OAuth token request
type TokenRequest struct {
	GrantType    string `form:"grant_type" binding:"required"`
	Scope        string `form:"scope"`
	ClientID     string `form:"client_id"`
	ClientSecret string `form:"client_secret"`
}

// TokenResponse represents the OAuth token response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

// TokenErrorResponse represents an OAuth error response
type TokenErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
}

// HydraHookRequest represents the request from Hydra token hook
type HydraHookRequest struct {
	ClientID      string                 `json:"client_id"`
	GrantedScopes []string               `json:"granted_scopes"`
	Subject       string                 `json:"subject"`
	Session       map[string]interface{} `json:"session"`
}

// HydraHookResponse represents the response to Hydra token hook
type HydraHookResponse struct {
	Session HydraSession `json:"session"`
}

// HydraSession contains the session data for the token
type HydraSession struct {
	AccessToken map[string]interface{} `json:"access_token"`
}
