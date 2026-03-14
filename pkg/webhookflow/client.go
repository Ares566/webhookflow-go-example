package webhookflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const DefaultBaseURL = "https://api.webhookflow.pro"

// Client communicates with the WebhookFlow API.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	token      string
}

// NewClient creates a new WebhookFlow API client with sensible defaults.
func NewClient() *Client {
	return &Client{
		BaseURL: DefaultBaseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetToken sets the JWT access token used for authenticated requests.
func (c *Client) SetToken(token string) {
	c.token = token
}

// Token returns the current JWT access token.
func (c *Client) Token() string {
	return c.token
}

// Register creates a new user account.
func (c *Client) Register(req RegisterRequest) (*RegisterResponse, error) {
	var resp RegisterResponse
	if err := c.doJSON(http.MethodPost, "/v1/auth/register", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// VerifyEmail confirms a user's email address using the token received via email.
func (c *Client) VerifyEmail(verificationToken string) (*VerifyEmailResponse, error) {
	var resp VerifyEmailResponse
	path := fmt.Sprintf("/v1/auth/verify-email?token=%s", verificationToken)
	if err := c.doJSON(http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Login authenticates a user and returns a JWT access token.
// The token is automatically stored in the client for subsequent requests.
func (c *Client) Login(req LoginRequest) (*LoginResponse, error) {
	var resp LoginResponse
	if err := c.doJSON(http.MethodPost, "/v1/auth/login", nil, req, &resp); err != nil {
		return nil, err
	}
	c.token = resp.Token
	return &resp, nil
}

// CreateProject creates a new project. Requires a valid JWT token.
func (c *Client) CreateProject(req CreateProjectRequest) (*Project, error) {
	var resp Project
	headers := map[string]string{"Authorization": "Bearer " + c.token}
	if err := c.doJSON(http.MethodPost, "/v1/projects", headers, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateEndpoint creates a webhook endpoint within a project. Requires a valid JWT token.
func (c *Client) CreateEndpoint(projectID string, req CreateEndpointRequest) (*Endpoint, error) {
	var resp Endpoint
	path := fmt.Sprintf("/v1/projects/%s/endpoints", projectID)
	headers := map[string]string{"Authorization": "Bearer " + c.token}
	if err := c.doJSON(http.MethodPost, path, headers, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateWebhookEvent sends a webhook event. Authenticates with the project API key via the X-Authorization header.
func (c *Client) CreateWebhookEvent(projectAPIKey string, req CreateWebhookEventRequest) (*CreateWebhookEventResponse, error) {
	var resp CreateWebhookEventResponse
	headers := map[string]string{"X-Authorization": "Bearer " + projectAPIKey}
	if err := c.doJSON(http.MethodPost, "/v1/webhooks", headers, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetWebhookStatus retrieves the delivery status of a webhook event. Requires a valid JWT token.
func (c *Client) GetWebhookStatus(webhookID string) (*WebhookStatusResponse, error) {
	var resp WebhookStatusResponse
	path := fmt.Sprintf("/v1/webhooks/%s", webhookID)
	headers := map[string]string{"Authorization": "Bearer " + c.token}
	if err := c.doJSON(http.MethodGet, path, headers, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) doJSON(method, path string, headers map[string]string, body any, result any) error {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("webhookflow: failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("webhookflow: failed to create request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhookflow: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("webhookflow: failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return &APIError{
			StatusCode: resp.StatusCode,
			Body:       string(respBody),
		}
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("webhookflow: failed to unmarshal response: %w", err)
		}
	}

	return nil
}
