package main

import (
	"context"
	"cpaas_oauth_wrapper/db"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	hydra "github.com/ory/hydra-client-go/v2"
)

var hydraClient *hydra.APIClient

type HydraHookResponse struct {
	Session struct {
		AccessToken map[string]interface{} `json:"access_token"`
	} `json:"session"`
}

type HydraHookRequest struct {
	ClientID      string                 `json:"client_id"`
	GrantedScopes []string               `json:"granted_scopes"`
	Subject       string                 `json:"subject"`
	Session       map[string]interface{} `json:"session"`
}

func init() {
	// Hydra Admin API (default port 4445)
	// Use HYDRA_ADMIN_URL env var or default to localhost for local development
	hydraAdminURL := os.Getenv("HYDRA_ADMIN_URL")
	if hydraAdminURL == "" {
		hydraAdminURL = "http://localhost:4445"
	}
	configuration := hydra.NewConfiguration()
	configuration.Servers = hydra.ServerConfigurations{{URL: hydraAdminURL}}
	hydraClient = hydra.NewAPIClient(configuration)
}

func main() {
	r := gin.Default()

	// 1. LOGIN HANDLER: Verify the user identity
	r.GET("/login", func(c *gin.Context) {
		challenge := c.Query("login_challenge")

		// In production, verify user 'psmw' and password against your Postgres DB here.
		// For now, we auto-accept the login for the subject "psmw".
		acceptLogin := hydra.NewAcceptOAuth2LoginRequest("psmw")
		acceptLogin.Remember = hydra.PtrBool(true)

		resp, _, err := hydraClient.OAuth2API.AcceptOAuth2LoginRequest(context.Background()).
			LoginChallenge(challenge).
			AcceptOAuth2LoginRequest(*acceptLogin).
			Execute()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Redirect(http.StatusFound, resp.RedirectTo)
	})

	// 2. CONSENT HANDLER: "Bake" Velocity-Middleware details into the JWT
	r.GET("/consent", func(c *gin.Context) {
		challenge := c.Query("consent_challenge")

		// DATA FETCHING: Query your Postgres 'psmw' user data for these values.
		// These fields are based on your Velocity-Middleware FSD.
		middlewareClaims := map[string]interface{}{
			"api":        "FlowID_From_DB", // FlowID as configured in FSD
			"senderid":   "UJJIVN",         // SMS SenderID Reference
			"campaignid": "Purpose_ID",     // Unique campaign Name
			"channel":    "trans",          // promo/trans/otp
		}

		acceptConsent := hydra.NewAcceptOAuth2ConsentRequest()
		acceptConsent.GrantScope = []string{"openid", "offline"}

		// This "session" data will be available in the Access Token claims.
		acceptConsent.Session = &hydra.AcceptOAuth2ConsentRequestSession{
			AccessToken: middlewareClaims,
		}

		resp, _, err := hydraClient.OAuth2API.AcceptOAuth2ConsentRequest(context.Background()).
			ConsentChallenge(challenge).
			AcceptOAuth2ConsentRequest(*acceptConsent).
			Execute()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Redirect(http.StatusFound, resp.RedirectTo)
	})

	r.POST("/token-hook", tokenHookHandler)

	fmt.Println("Oauth Wrapper Service started on :8080")
	r.Run(":8080")
}

func tokenHookHandler(c *gin.Context) {
	// 1. Security check: Validate the secret from Hydra config
	// Load this from your .env or export
	expectedKey := os.Getenv("OAUTH2_TOKEN_HOOK_AUTH_CONFIG_VALUE")
	if c.Request.Header.Get("X-Token-Hook-Key") != expectedKey {
		fmt.Println("Found tokken", expectedKey, "| Got token: ", c.Request.Header.Get("X-Token-Hook-Key"))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var body HydraHookRequest
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
	}

	// 2. Extract ClientID from Hydra's request body (Hydra sends this automatically)
	// For M2M, you fetch the specific metadata for this client
	var flowID, senderID string
	switch body.ClientID {
	case "machine-client-01":
		//Fetch respective data from db
		flowID = "FlowID_UJJ"
		senderID = "UJJIVN"
	case "vendor-airtel":
		//Fetch respective data from db
		flowID = "FlowID_AIRTEL_PROMO"
		senderID = "AIRTEL"
	default:
		//Fetch respective data from db
		flowID = "DEFAULT_FLOW"
		senderID = "GENERIC"
	}

	resp := HydraHookResponse{}
	resp.Session.AccessToken = map[string]interface{}{
		"flow_id":  flowID, // Data previously in client metadata [cite: 18]
		"senderid": senderID,
		"channel":  "sms",
		"test":     "hitesh",
	}

	c.JSON(http.StatusOK, resp)
}

// This Go function is called by your machine instead of calling Hydra directly
// It acts as a proxy to "bake" extra DB secrets during the token request
func GetMachineToken(c *gin.Context) {
	clientId := c.PostForm("client_id")
	clientSecret := c.PostForm("client_secret")

	// 1. Verify credentials with Hydra Admin
	// 2. FETCH FROM POSTGRES: Get the backend password for this clientId
	var backendPass string
	db.PgConnection.QueryRow("SELECT pass FROM channel_creds WHERE client_id=$1", clientId).Scan(&backendPass)

	// 3. Request Token from Hydra with "Baking"
	fmt.Printf("Found clientId: %s, clientSecret %s", clientId, clientSecret)
	// Note: You use the 'session' parameter in the Admin API to inject data
	fmt.Println("Baking backend password into JWT for:", clientId)
}
