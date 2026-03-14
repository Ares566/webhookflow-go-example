package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Ares566/webhookflow-go-example/pkg/webhookflow"
)

func main() {
	client := webhookflow.NewClient()

	// Step 1: Register a new user account.
	fmt.Println("=== Step 1: Register ===")
	// TODO: set your own email and password
	regResp, err := client.Register(webhookflow.RegisterRequest{
		Email:     "john.doe@example.com",
		Password:  "SecurePass123!",
		FirstName: "John",
		LastName:  "Doe",
	})
	if err != nil {
		log.Fatalf("Register failed: %v", err)
	}
	printJSON(regResp)
	fmt.Printf("User ID: %s\n\n", regResp.User.ID)

	// Step 2: Verify email address.
	// In a real scenario you would extract the token from the verification email.
	// Here we just demonstrate the API call.
	fmt.Println("=== Step 2: Verify Email ===")
	verificationToken := "YXsSrm07WwDI3qYaOIAthFHDKBGptgnn"
	if verificationToken == "" {
		fmt.Println("Skipped: set WEBHOOKFLOW_VERIFICATION_TOKEN env var with the token from your email.")
		fmt.Println()
	} else {
		verifyResp, err := client.VerifyEmail(verificationToken)
		if err != nil {
			log.Fatalf("VerifyEmail failed: %v", err)
		}
		printJSON(verifyResp)
		fmt.Println()
	}

	// Step 3: Login to obtain a JWT access token.
	fmt.Println("=== Step 3: Login ===")
	loginResp, err := client.Login(webhookflow.LoginRequest{
		Email:    "john.doe@example.com",
		Password: "SecurePass123!",
	})
	if err != nil {
		log.Fatalf("Login failed: %v", err)
	}
	fmt.Printf("Token acquired, expires at: %s\n\n", loginResp.ExpiresAt)

	// Step 4: Create a new project.
	fmt.Println("=== Step 4: Create Project ===")
	project, err := client.CreateProject(webhookflow.CreateProjectRequest{
		Name:        "My E-commerce App",
		Description: "Production webhook endpoints for order processing",
	})
	if err != nil {
		log.Fatalf("CreateProject failed: %v", err)
	}
	printJSON(project)
	fmt.Printf("Project ID: %s\n", project.ID)
	fmt.Printf("API Key:    %s\n\n", project.APIKey)

	// Step 5: Create a webhook endpoint inside the project.
	fmt.Println("=== Step 5: Create Endpoint ===")
	// TODO: set your own real endpoint URL and headers
	endpoint, err := client.CreateEndpoint(project.ID, webhookflow.CreateEndpointRequest{
		URL: "https://myapp.example.com/webhooks/orders",
		Headers: map[string]string{
			"Authorization": "Bearer token123",
		},
	})
	if err != nil {
		log.Fatalf("CreateEndpoint failed: %v", err)
	}
	printJSON(endpoint)
	fmt.Printf("Endpoint ID: %s\n\n", endpoint.ID)

	// Step 6: Send a webhook event (authenticated with the project API key).
	fmt.Println("=== Step 6: Send Webhook Event ===")
	eventResp, err := client.CreateWebhookEvent(project.APIKey, webhookflow.CreateWebhookEventRequest{
		EndpointID: endpoint.ID,
		EventType:  "order.created",
		Headers: map[string]string{
			"X-Request-ID": "req_123456",
		},
		Payload: map[string]any{
			"order_id": "ORD-12345",
			"customer": map[string]any{
				"name":  "Jane Smith",
				"email": "jane.smith@example.com",
			},
			"total":    59.98,
			"currency": "USD",
		},
	})
	if err != nil {
		log.Fatalf("CreateWebhookEvent failed: %v", err)
	}
	printJSON(eventResp)
	webhookID := eventResp.Data.Event.ID
	fmt.Printf("Webhook Event ID: %s\n\n", webhookID)

	// Step 7: Check the delivery status of the webhook event.
	fmt.Println("=== Step 7: Check Delivery Status ===")
	// Give the platform a moment to process the delivery.
	time.Sleep(2 * time.Second)

	status, err := client.GetWebhookStatus(webhookID)
	if err != nil {
		log.Fatalf("GetWebhookStatus failed: %v", err)
	}
	printJSON(status)
	fmt.Printf("Delivery status: %s\n", status.Data.Status)
}

func printJSON(v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(data))
}
