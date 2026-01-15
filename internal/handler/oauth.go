package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"cpaas_oauth_wrapper/internal/model"
	"cpaas_oauth_wrapper/pkg/logger"

	"github.com/gin-gonic/gin"
)

// OAuthHandler handles OAuth-related endpoints
type OAuthHandler struct {
	hydraPublicURL  string
	tokenHookSecret string
}

// NewOAuthHandler creates a new OAuth handler
func NewOAuthHandler(hydraPublicURL, tokenHookSecret string) *OAuthHandler {
	return &OAuthHandler{
		hydraPublicURL:  hydraPublicURL,
		tokenHookSecret: tokenHookSecret,
	}
}

// TokenHook handles Hydra's token hook callback
// POST /token-hook
func (h *OAuthHandler) TokenHook(c *gin.Context) {
	// Validate the secret from Hydra
	if c.GetHeader("X-Token-Hook-Key") != h.tokenHookSecret {
		logger.Warn("Token hook unauthorized: invalid secret")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var body model.HydraHookRequest
	if err := c.BindJSON(&body); err != nil {
		logger.Error("Token hook: failed to parse request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	logger.Info("Token hook called for client: %s, scopes: %v", body.ClientID, body.GrantedScopes)

	// Build response with custom claims to embed in token
	resp := model.HydraHookResponse{}
	resp.Session.AccessToken = map[string]interface{}{
		"client_id": body.ClientID,
		"scopes":    body.GrantedScopes,
		"channel":   "sms",
	}

	c.JSON(http.StatusOK, resp)
}

// GenerateToken proxies token requests to Hydra
// POST /oauth/token
func (h *OAuthHandler) GenerateToken(c *gin.Context) {
	// Extract client credentials - support both Basic Auth and form data
	clientID, clientSecret, hasBasicAuth := c.Request.BasicAuth()

	if !hasBasicAuth {
		clientID = c.PostForm("client_id")
		clientSecret = c.PostForm("client_secret")
	}

	// Validate required fields
	if clientID == "" || clientSecret == "" {
		c.JSON(http.StatusBadRequest, model.TokenErrorResponse{
			Error:            "invalid_request",
			ErrorDescription: "client_id and client_secret are required",
		})
		return
	}

	grantType := c.PostForm("grant_type")
	if grantType == "" {
		c.JSON(http.StatusBadRequest, model.TokenErrorResponse{
			Error:            "invalid_request",
			ErrorDescription: "grant_type is required",
		})
		return
	}

	scope := c.PostForm("scope")
	if scope == "" {
		scope = "openid"
	}

	logger.Info("[Token Request] client_id=%s, grant_type=%s, scope=%s", clientID, grantType, scope)

	// Build form data for Hydra request
	formData := url.Values{}
	formData.Set("grant_type", grantType)
	formData.Set("scope", scope)

	// Create request to Hydra's token endpoint
	req, err := http.NewRequest("POST", h.hydraPublicURL+"/oauth2/token", strings.NewReader(formData.Encode()))
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.TokenErrorResponse{
			Error:            "server_error",
			ErrorDescription: "Failed to create token request",
		})
		return
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(clientID, clientSecret)

	// Execute request to Hydra
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("[Token Error] Failed to reach Hydra: %v", err)
		c.JSON(http.StatusBadGateway, model.TokenErrorResponse{
			Error:            "server_error",
			ErrorDescription: "Failed to connect to authorization server",
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.TokenErrorResponse{
			Error:            "server_error",
			ErrorDescription: "Failed to read token response",
		})
		return
	}

	// Forward error responses
	if resp.StatusCode != http.StatusOK {
		var errResp model.TokenErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			c.JSON(resp.StatusCode, model.TokenErrorResponse{
				Error:            "server_error",
				ErrorDescription: string(body),
			})
			return
		}
		c.JSON(resp.StatusCode, errResp)
		return
	}

	// Parse and return successful response
	var tokenResp model.TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		c.JSON(http.StatusInternalServerError, model.TokenErrorResponse{
			Error:            "server_error",
			ErrorDescription: "Failed to parse token response",
		})
		return
	}

	logger.Info("[Token Success] client_id=%s, token_type=%s", clientID, tokenResp.TokenType)
	c.JSON(http.StatusOK, tokenResp)
}

// SetupRoutes registers OAuth routes
func (h *OAuthHandler) SetupRoutes(r *gin.Engine) {
	r.POST("/token-hook", h.TokenHook)
	r.POST("/oauth/token", h.GenerateToken)
}
