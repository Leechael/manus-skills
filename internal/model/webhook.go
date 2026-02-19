package model

// CreateWebhookRequest is used to create a webhook.
type CreateWebhookRequest struct {
	Webhook WebhookURL `json:"webhook"`
}

// WebhookURL holds the webhook endpoint URL.
type WebhookURL struct {
	URL string `json:"url"`
}

// CreateWebhookResponse is the response from creating a webhook.
type CreateWebhookResponse struct {
	WebhookID string `json:"webhook_id"`
}
