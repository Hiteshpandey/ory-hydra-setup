package model

// SMSRequest represents the incoming SMS send request
type SMSRequest struct {
	API        string    `json:"api" binding:"required"`
	SenderID   string    `json:"senderid" binding:"required"`
	CampaignID string    `json:"campaignid" binding:"required"`
	Channel    string    `json:"channel"`
	ShortURL   bool      `json:"shorturl"`
	TemplateID string    `json:"templateid"`
	DCS        int       `json:"dcs"`
	Data       []SMSData `json:"data" binding:"required,min=1"`
	
	// FeedID is mapped internally based on channel - not from client request
	FeedID     int       `json:"-"`
}

// SMSData represents individual SMS message data
type SMSData struct {
	TransactionID string `json:"transactionid"`
	International bool   `json:"international"`
	CountryCode   string `json:"countrycode"`
	Number        string `json:"number" binding:"required"`
	Message       string `json:"message" binding:"required"`
	URL           string `json:"url"`
}

// SMSResponse represents the SMS send response
type SMSResponse struct {
	Status        string      `json:"status"`
	MessageID     string      `json:"message_id,omitempty"`
	TransactionID string      `json:"transaction_id,omitempty"`
	CreditsUsed   int         `json:"credits_used,omitempty"`
	Results       []SMSResult `json:"results,omitempty"`
	Error         string      `json:"error,omitempty"`
	Message       string      `json:"message,omitempty"`
}

// SMSResult represents individual SMS result in batch
type SMSResult struct {
	Number    string `json:"number"`
	Status    string `json:"status"`
	MessageID string `json:"message_id,omitempty"`
	Error     string `json:"error,omitempty"`
}
