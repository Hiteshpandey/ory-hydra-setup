package service

import (
	"context"
	"fmt"

	"cpaas_oauth_wrapper/internal/model"
	"cpaas_oauth_wrapper/internal/repository"
	"cpaas_oauth_wrapper/pkg/logger"
)

// GatewayService handles SMS/Email/WhatsApp business logic
type GatewayService struct {
	repo *repository.UserRepository
}

// NewGatewayService creates a new gateway service
func NewGatewayService(repo *repository.UserRepository) *GatewayService {
	return &GatewayService{
		repo: repo,
	}
}

// SendSMS processes and sends SMS messages
func (s *GatewayService) SendSMS(ctx context.Context, req *model.SMSRequest) (*model.SMSResponse, error) {
	logger.Info("Processing SMS: api=%s, senderid=%s, count=%d", req.API, req.SenderID, len(req.Data))

	// Validate request
	if len(req.Data) == 0 {
		return nil, fmt.Errorf("no messages to send")
	}

	// Process each message
	results := make([]model.SMSResult, 0, len(req.Data))
	successCount := 0

	for _, msg := range req.Data {
		// Set default country code
		if msg.CountryCode == "" {
			msg.CountryCode = "91"
		}

		// Generate transaction ID if not provided
		txnID := msg.TransactionID
		if txnID == "" {
			txnID = generateTransactionID()
		}

		// TODO: Send to actual SMS gateway/queue
		// For now, simulate success
		logger.Debug("Sending SMS to %s: %s", msg.Number, truncateMessage(msg.Message, 50))

		results = append(results, model.SMSResult{
			Number:    msg.Number,
			Status:    "queued",
			MessageID: fmt.Sprintf("MSG_%s", txnID),
		})
		successCount++
	}

	return &model.SMSResponse{
		Status:        "success",
		MessageID:     results[0].MessageID,
		TransactionID: req.Data[0].TransactionID,
		CreditsUsed:   successCount,
		Results:       results,
	}, nil
}

// generateTransactionID creates a unique transaction ID
func generateTransactionID() string {
	// TODO: Use UUID or better ID generation
	return fmt.Sprintf("TXN%d", getTimestamp())
}

func getTimestamp() int64 {
	return context.Background().Value("timestamp").(int64)
}

// truncateMessage truncates a message for logging
func truncateMessage(msg string, maxLen int) string {
	if len(msg) <= maxLen {
		return msg
	}
	return msg[:maxLen] + "..."
}
