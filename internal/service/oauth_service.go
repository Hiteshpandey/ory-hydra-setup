package service

import (
	"cpaas_oauth_wrapper/internal/repository"
	"cpaas_oauth_wrapper/pkg/logger"
)

// OAuthService handles OAuth business logic
type OAuthService struct {
	repo *repository.UserRepository
}

// NewOAuthService creates a new OAuth service
func NewOAuthService(repo *repository.UserRepository) *OAuthService {
	return &OAuthService{
		repo: repo,
	}
}

// GetClientMetadata retrieves client metadata for token enrichment
func (s *OAuthService) GetClientMetadata(clientID string) (map[string]interface{}, error) {
	logger.Debug("Getting metadata for client: %s", clientID)

	// Get user credentials from database
	creds, err := s.repo.GetUserByClientID(clientID)
	if err != nil {
		logger.Warn("Client not found in DB: %s, using defaults", clientID)
		return map[string]interface{}{
			"flow_id":  "DEFAULT_FLOW",
			"senderid": "GENERIC",
			"channel":  "sms",
		}, nil
	}

	return map[string]interface{}{
		"flow_id":  creds.FlowID,
		"senderid": creds.SenderID,
		"channel":  creds.Channel,
	}, nil
}
