package model

import "time"

// DLRRequest represents incoming DLR callback data
type DLRRequest struct {
	MessageID     string    `json:"message_id"`
	TransactionID string    `json:"transaction_id"`
	Number        string    `json:"number"`
	Status        string    `json:"status"`
	StatusCode    string    `json:"status_code"`
	DeliveredAt   time.Time `json:"delivered_at"`
	ErrorCode     string    `json:"error_code,omitempty"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}

// DLRResponse represents the response to DLR callback
type DLRResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// DLRRecord represents DLR data stored in database
type DLRRecord struct {
	ID            int64     `json:"id"`
	MessageID     string    `json:"message_id"`
	TransactionID string    `json:"transaction_id"`
	Number        string    `json:"number"`
	Status        string    `json:"status"`
	StatusCode    string    `json:"status_code"`
	DeliveredAt   time.Time `json:"delivered_at"`
	ReceivedAt    time.Time `json:"received_at"`
	ErrorCode     string    `json:"error_code,omitempty"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}
