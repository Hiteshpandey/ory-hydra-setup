package handler

import (
	"net/http"

	"cpaas_oauth_wrapper/internal/model"
	"cpaas_oauth_wrapper/internal/service"
	"cpaas_oauth_wrapper/pkg/logger"

	"github.com/gin-gonic/gin"
)

// GatewayHandler handles API gateway endpoints (SMS, Email, etc.)
type GatewayHandler struct {
	smsService *service.GatewayService
}

// NewGatewayHandler creates a new gateway handler
func NewGatewayHandler(smsService *service.GatewayService) *GatewayHandler {
	return &GatewayHandler{
		smsService: smsService,
	}
}

// SendSMS handles SMS send requests
// POST /sms-send
func (h *GatewayHandler) SendSMS(c *gin.Context) {
	var req model.SMSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("SMS request validation failed: %v", err)
		c.JSON(http.StatusBadRequest, model.SMSResponse{
			Status:  "failed",
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	// Get client info from JWT claims (set by middleware)
	clientID, _ := c.Get("client_id")
	logger.Info("[SMS Request] client_id=%v, senderid=%s, campaign=%s, count=%d",
		clientID, req.SenderID, req.CampaignID, len(req.Data))

	// TODO: Validate JWT claims match request parameters
	// extFlowID, _ := c.Get("ext_flow_id")
	// extSenderID, _ := c.Get("ext_sender_id")

	// Process SMS through service
	response, err := h.smsService.SendSMS(c.Request.Context(), &req)
	if err != nil {
		logger.Error("[SMS Error] %v", err)
		c.JSON(http.StatusInternalServerError, model.SMSResponse{
			Status:  "failed",
			Error:   "server_error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// SendEmail handles Email send requests (TODO)
// POST /email-send
func (h *GatewayHandler) SendEmail(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"status":  "error",
		"message": "Email endpoint not implemented yet",
	})
}

// SendWhatsApp handles WhatsApp send requests (TODO)
// POST /whatsapp-send
func (h *GatewayHandler) SendWhatsApp(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"status":  "error",
		"message": "WhatsApp endpoint not implemented yet",
	})
}

// SendRCS handles RCS send requests (TODO)
// POST /rcs-send
func (h *GatewayHandler) SendRCS(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"status":  "error",
		"message": "RCS endpoint not implemented yet",
	})
}

// SetupRoutes registers gateway routes with JWT middleware
func (h *GatewayHandler) SetupRoutes(r *gin.Engine, authMiddleware gin.HandlerFunc) {
	api := r.Group("/")
	api.Use(authMiddleware)
	{
		api.POST("/sms-send", h.SendSMS)
		api.POST("/email-send", h.SendEmail)
		api.POST("/whatsapp-send", h.SendWhatsApp)
		api.POST("/rcs-send", h.SendRCS)
	}
}
