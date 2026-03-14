package webhookflow

import (
	"strconv"
	"time"
)

// --- Request types ---

// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// LoginRequest represents the payload for user login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// CreateProjectRequest represents the payload for creating a new project.
type CreateProjectRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// CreateEndpointRequest represents the payload for creating a webhook endpoint.
type CreateEndpointRequest struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// CreateWebhookEventRequest represents the payload for sending a webhook event.
type CreateWebhookEventRequest struct {
	EndpointID string            `json:"endpoint_id"`
	EventType  string            `json:"event_type"`
	Headers    map[string]string `json:"headers"`
	Payload    map[string]any    `json:"payload"`
}

// --- Response types ---

// User represents a WebhookFlow user.
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	FirstName     string    `json:"first_name"`
	LastName      string    `json:"last_name"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

// RegisterResponse is returned after successful registration.
type RegisterResponse struct {
	User      User   `json:"user"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

// VerifyEmailResponse is returned after successful email verification.
type VerifyEmailResponse struct {
	Message string `json:"message"`
}

// LoginResponse is returned after successful login.
type LoginResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
	User      User   `json:"user"`
}

// Project represents a WebhookFlow project.
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	APIKey      string    `json:"api_key"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Endpoint represents a webhook endpoint within a project.
type Endpoint struct {
	ID        string            `json:"id"`
	ProjectID string            `json:"project_id"`
	URL       string            `json:"url"`
	Headers   map[string]string `json:"headers"`
	IsActive  bool              `json:"is_active"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// WebhookEventEndpoint is a short endpoint summary returned inside webhook responses.
type WebhookEventEndpoint struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	IsActive bool   `json:"is_active"`
}

// WebhookEvent represents a webhook event record.
type WebhookEvent struct {
	ID          string         `json:"id"`
	ProjectID   string         `json:"project_id"`
	EndpointID  string         `json:"endpoint_id"`
	EventType   string         `json:"event_type"`
	Payload     map[string]any `json:"payload"`
	Status      string         `json:"status"`
	Attempts    int            `json:"attempts"`
	MaxAttempts int            `json:"max_attempts"`
	CreatedAt   time.Time      `json:"created_at"`
}

// CreateWebhookEventData is the data block returned when a webhook event is created.
type CreateWebhookEventData struct {
	CanRetry              bool                 `json:"can_retry"`
	CircuitBreakerState   string               `json:"circuit_breaker_state"`
	Endpoint              WebhookEventEndpoint `json:"endpoint"`
	EstimatedDeliveryTime string               `json:"estimated_delivery_time"`
	Event                 WebhookEvent         `json:"event"`
	NextRetryIn           string               `json:"next_retry_in"`
}

// CreateWebhookEventResponse is returned after creating a webhook event.
type CreateWebhookEventResponse struct {
	Status string                 `json:"status"`
	Data   CreateWebhookEventData `json:"data"`
}

// DeliveryAttempt represents a single delivery attempt for a webhook event.
type DeliveryAttempt struct {
	AttemptNumber  int    `json:"attempt_number"`
	AttemptedAt    string `json:"attempted_at"`
	DurationMs     int    `json:"duration_ms"`
	HTTPStatusCode int    `json:"http_status_code"`
}

// WebhookStatusData is the data block returned when checking webhook delivery status.
type WebhookStatusData struct {
	ID                 string               `json:"id"`
	EventType          string               `json:"event_type"`
	Payload            map[string]any       `json:"payload"`
	Status             string               `json:"status"`
	Attempts           int                  `json:"attempts"`
	CanRetry           bool                 `json:"can_retry"`
	Endpoint           WebhookEventEndpoint `json:"endpoint"`
	DeliveryAttempts   []DeliveryAttempt    `json:"delivery_attempts"`
	EstimatedNextRetry *string              `json:"estimated_next_retry"`
}

// WebhookStatusResponse is returned when querying webhook delivery status.
type WebhookStatusResponse struct {
	Status string            `json:"status"`
	Data   WebhookStatusData `json:"data"`
}

// APIError represents an error returned by the WebhookFlow API.
type APIError struct {
	StatusCode int
	Body       string
}

// Error implements the error interface for APIError.
func (e *APIError) Error() string {
	return "webhookflow: API error (HTTP " + strconv.Itoa(e.StatusCode) + "): " + e.Body
}
