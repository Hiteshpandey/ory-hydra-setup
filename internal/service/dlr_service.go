package service

import (
	"context"
	"time"

	"cpaas_oauth_wrapper/internal/model"
	"cpaas_oauth_wrapper/internal/repository"
	"cpaas_oauth_wrapper/pkg/logger"
)

// DLRService handles DLR processing business logic
type DLRService struct {
	repo *repository.UserRepository
}

// NewDLRService creates a new DLR service
func NewDLRService(repo *repository.UserRepository) *DLRService {
	return &DLRService{
		repo: repo,
	}
}

// ProcessDLR processes incoming DLR callbacks
func (s *DLRService) ProcessDLR(ctx context.Context, req *model.DLRRequest) error {
	logger.Info("Processing DLR: message_id=%s, status=%s", req.MessageID, req.Status)

	// Create DLR record
	record := &model.DLRRecord{
		MessageID:     req.MessageID,
		TransactionID: req.TransactionID,
		Number:        req.Number,
		Status:        req.Status,
		StatusCode:    req.StatusCode,
		DeliveredAt:   req.DeliveredAt,
		ReceivedAt:    time.Now(),
		ErrorCode:     req.ErrorCode,
		ErrorMessage:  req.ErrorMessage,
	}

	// TODO: Save to database
	// err := s.repo.SaveDLR(record)
	// if err != nil {
	//     return fmt.Errorf("failed to save DLR: %w", err)
	// }

	logger.Debug("DLR processed: %+v", record)

	// TODO: Send DLR to webhook/callback URL if configured
	// TODO: Update message status in database

	return nil
}

// GetDLRByMessageID retrieves DLR status by message ID
func (s *DLRService) GetDLRByMessageID(ctx context.Context, messageID string) (*model.DLRRecord, error) {
	logger.Debug("Getting DLR for message: %s", messageID)

	// TODO: Implement database lookup
	return nil, nil
}
