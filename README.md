# WebhookFlow Go Example

A Go example project demonstrating how to use the [WebhookFlow](https://webhookflow.pro) webhook delivery service.

WebhookFlow provides reliable, scalable infrastructure for webhook delivery with automatic retries, circuit breakers, and comprehensive analytics.

## Project Structure

```
.
├── main.go                      # Step-by-step usage example
├── pkg/
│   └── webhookflow/
│       ├── client.go            # HTTP client with all API methods
│       └── models.go            # Request/response types
├── go.mod
└── README.md
```

## Prerequisites

- [Go 1.23+](https://go.dev/dl/)
- A valid email address for registration
- A webhook endpoint URL for testing (e.g. [webhook.site](https://webhook.site/))

## Getting Started

1. **Clone the repository:**

   ```sh
   git clone https://github.com/webhookflow/webhookflow-go-example.git
   cd webhookflow-go-example
   ```

2. **Set environment variables:**

   ```sh
   export WEBHOOKFLOW_EMAIL="your-email@example.com"
   export WEBHOOKFLOW_PASSWORD="YourSecurePass123!"
   export WEBHOOKFLOW_ENDPOINT_URL="https://webhook.site/your-unique-id"
   ```

3. **Run the example:**

   ```sh
   go run main.go
   ```

## Client Package

The `pkg/webhookflow` package provides a typed Go client for the WebhookFlow API. It covers the full quick-start workflow:

| Method | Description |
|---|---|
| `Register` | Create a new user account |
| `VerifyEmail` | Verify email address with the token from email |
| `Login` | Authenticate and obtain a JWT access token |
| `CreateProject` | Create a new project to organize webhooks |
| `CreateEndpoint` | Add a webhook destination endpoint to a project |
| `CreateWebhookEvent` | Send a webhook event (authenticated with project API key) |
| `GetWebhookStatus` | Check the delivery status of a webhook event |

### Usage

```go
package main

import "github.com/webhookflow/webhookflow-go-example/pkg/webhookflow"

func main() {
    client := webhookflow.NewClient()

    // Register
    reg, _ := client.Register(webhookflow.RegisterRequest{
        Email:     "user@example.com",
        Password:  "SecurePass123!",
        FirstName: "John",
        LastName:  "Doe",
    })

    // Login
    login, _ := client.Login(webhookflow.LoginRequest{
        Email:    "user@example.com",
        Password: "SecurePass123!",
    })
    // JWT token is automatically stored in the client after login.

    // Create a project
    project, _ := client.CreateProject(webhookflow.CreateProjectRequest{
        Name: "My App",
    })

    // Create an endpoint
    endpoint, _ := client.CreateEndpoint(project.ID, webhookflow.CreateEndpointRequest{
        URL:     "https://webhook.site/your-id",
        Headers: map[string]string{"Authorization": "Bearer token123"},
    })

    // Send a webhook event (uses project API key, not JWT)
    event, _ := client.CreateWebhookEvent(project.APIKey, webhookflow.CreateWebhookEventRequest{
        EndpointID: endpoint.ID,
        EventType:  "order.created",
        Headers:    map[string]string{},
        Payload:    map[string]any{"order_id": "ORD-001"},
    })

    // Check delivery status
    status, _ := client.GetWebhookStatus(event.Data.Event.ID)
    fmt.Println(status.Data.Status)
}
```

## API Reference

Full documentation is available at [webhookflow.pro](https://webhookflow.pro).

## License

MIT