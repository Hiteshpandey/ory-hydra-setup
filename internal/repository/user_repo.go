package repository

import (
	"database/sql"
	"fmt"

	"cpaas_oauth_wrapper/pkg/database"
	"cpaas_oauth_wrapper/pkg/logger"
)

// UserCredentials represents user/client credentials from database
type UserCredentials struct {
	ID           int64
	ClientID     string
	FlowID       string
	SenderID     string
	Channel      string
	TemplateID   string
	CampaignID   string
}

// UserRepository handles user-related database operations
type UserRepository struct {
	db *database.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetUserByClientID retrieves user credentials by client ID
func (r *UserRepository) GetUserByClientID(clientID string) (*UserCredentials, error) {
	query := `
		SELECT id, client_id, flow_id, sender_id, channel, template_id, campaign_id
		FROM user_credentials
		WHERE client_id = $1
	`

	var creds UserCredentials
	err := r.db.QueryRow(query, clientID).Scan(
		&creds.ID,
		&creds.ClientID,
		&creds.FlowID,
		&creds.SenderID,
		&creds.Channel,
		&creds.TemplateID,
		&creds.CampaignID,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("client not found: %s", clientID)
	}
	if err != nil {
		logger.Error("Failed to get user by client_id: %v", err)
		return nil, err
	}

	return &creds, nil
}

// CreateUser creates a new user credential record
func (r *UserRepository) CreateUser(creds *UserCredentials) error {
	query := `
		INSERT INTO user_credentials (client_id, flow_id, sender_id, channel, template_id, campaign_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (client_id) DO UPDATE SET
			flow_id = EXCLUDED.flow_id,
			sender_id = EXCLUDED.sender_id,
			channel = EXCLUDED.channel
		RETURNING id
	`

	err := r.db.QueryRow(
		query,
		creds.ClientID,
		creds.FlowID,
		creds.SenderID,
		creds.Channel,
		creds.TemplateID,
		creds.CampaignID,
	).Scan(&creds.ID)

	if err != nil {
		logger.Error("Failed to create user: %v", err)
		return err
	}

	return nil
}

// UpdateUser updates an existing user credential record
func (r *UserRepository) UpdateUser(creds *UserCredentials) error {
	query := `
		UPDATE user_credentials
		SET flow_id = $2, sender_id = $3, channel = $4, template_id = $5, campaign_id = $6
		WHERE client_id = $1
	`

	result, err := r.db.Exec(
		query,
		creds.ClientID,
		creds.FlowID,
		creds.SenderID,
		creds.Channel,
		creds.TemplateID,
		creds.CampaignID,
	)

	if err != nil {
		logger.Error("Failed to update user: %v", err)
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found: %s", creds.ClientID)
	}

	return nil
}

// DeleteUser deletes a user credential record
func (r *UserRepository) DeleteUser(clientID string) error {
	query := `DELETE FROM user_credentials WHERE client_id = $1`

	result, err := r.db.Exec(query, clientID)
	if err != nil {
		logger.Error("Failed to delete user: %v", err)
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found: %s", clientID)
	}

	return nil
}
