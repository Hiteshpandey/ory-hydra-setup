package middleware

import (
	"net/http"

	"cpaas_oauth_wrapper/pkg/logger"
	"cpaas_oauth_wrapper/pkg/utils"

	"github.com/gin-gonic/gin"
)

// JWTAuth middleware validates Bearer token and extracts claims
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		token, err := utils.ExtractBearerToken(authHeader)
		if err != nil {
			logger.Warn("JWT Auth failed: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": err.Error(),
			})
			c.Abort()
			return
		}

		// Parse JWT claims (without verification - Hydra already verified)
		claims, err := utils.ParseJWTClaims(token)
		if err != nil {
			logger.Warn("JWT Parse failed: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid token",
			})
			c.Abort()
			return
		}

		// Store claims in context for handlers to use
		c.Set("claims", claims)
		c.Set("client_id", claims.ClientID)
		c.Set("token", token)

		// Also check ext claims (Hydra puts custom claims here)
		if claims.Ext.ClientID != "" {
			c.Set("ext_client_id", claims.Ext.ClientID)
			c.Set("ext_channel", claims.Ext.Channel)
			c.Set("ext_flow_id", claims.Ext.FlowID)
			c.Set("ext_sender_id", claims.Ext.SenderID)
		}

		c.Next()
	}
}
