package handler

import (
	"net/http"

	"cpaas_oauth_wrapper/internal/model"
	"cpaas_oauth_wrapper/internal/service"
	"cpaas_oauth_wrapper/pkg/logger"

	"github.com/gin-gonic/gin"
)

// DLRHandler handles DLR webhook endpoints
type DLRHandler struct {
	dlrService *service.DLRService
}

// NewDLRHandler creates a new DLR handler
func NewDLRHandler(dlrService *service.DLRService) *DLRHandler {
	return &DLRHandler{
		dlrService: dlrService,
	}
}

// Callback handles incoming DLR callbacks
// POST /dlr/callback
func (h *DLRHandler) Callback(c *gin.Context) {
	var req model.DLRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("DLR callback validation failed: %v", err)
		c.JSON(http.StatusBadRequest, model.DLRResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	logger.Info("[DLR Callback] message_id=%s, status=%s, number=%s",
		req.MessageID, req.Status, req.Number)

	// Process DLR through service
	err := h.dlrService.ProcessDLR(c.Request.Context(), &req)
	if err != nil {
		logger.Error("[DLR Error] %v", err)
		c.JSON(http.StatusInternalServerError, model.DLRResponse{
			Status:  "error",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.DLRResponse{
		Status:  "success",
		Message: "DLR received",
	})
}

// Incoming handles incoming messages (MO - Mobile Originated)
// POST /incoming
func (h *DLRHandler) Incoming(c *gin.Context) {
	// TODO: Implement incoming message handling
	logger.Info("[Incoming] Received incoming message")

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Incoming message received",
	})
}

// HealthCheck returns service health status
// GET /health
func (h *DLRHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "webhook",
	})
}

// SetupRoutes registers DLR webhook routes
func (h *DLRHandler) SetupRoutes(r *gin.Engine) {
	r.POST("/dlr/callback", h.Callback)
	r.POST("/incoming", h.Incoming)
	r.GET("/health", h.HealthCheck)
}
