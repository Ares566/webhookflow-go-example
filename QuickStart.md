# 🚀 Quick Start Guide

Get started with WebhookFlow in minutes. Learn how to send your first webhook in 7 simple steps.


## Introduction

Welcome to WebhookFlow! This guide will walk you through the essential steps to integrate webhook delivery into your application. By the end of this tutorial, you'll have sent your first webhook event and learned how to monitor its delivery status.

WebhookFlow provides a reliable, scalable infrastructure for webhook delivery with automatic retries, circuit breakers, and comprehensive analytics. Our platform ensures your webhooks are delivered successfully, even when destination endpoints experience temporary failures.

### Prerequisites

- A valid email address for account registration
- Basic understanding of REST APIs and HTTP requests
- cURL installed on your system (or any HTTP client like Postman)
- A webhook endpoint URL to test (you can use [webhook.site](https://webhook.site/) for testing)

#### Base URL

All API requests should be made to:

`https://api.webhookflow.pro`

1

### Register a New User Account

POST/v1/auth/register

First, you need to create a user account. Provide your email, password, first name, and last name. The password must be strong and not commonly used for security.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/auth/register' \
  --header 'Content-Type: application/json' \
  --data-raw '{
    "email": "john.doe@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

#### Request Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `email` | string | Required | Valid email address for your account |
| `password` | string | Required | Secure password (not commonly used) |
| `first_name` | string | Required | Your first name |
| `last_name` | string | Required | Your last name |

Response (201 Created)

```
{
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "email_verified": false,
      "created_at": "2024-01-15T10:30:00Z"
    }
    "token": "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxOTNiMDMzMC1hNTA1LTRkNjUtYjJlNy1jOTUzOTc2YzJlNTAiLCJleHAiOjE3NjkzNjAwNzB9.fpIoQQ1DxJy5aLahkmWvgctqxXziqpKVAkf-ACAsQxU",
    "expires_at": "2026-01-25T16:54:30.981651395Z"
}
```

#### What Happens Next?

A verification email will be sent to your email address. Check your inbox (and spam folder) for an email from WebhookFlow containing a verification token.



2

### Verify User Email Address

GET/v1/auth/verify-email

After registration, you'll receive an email with a verification token. Use this token to verify your email address and activate your account.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/auth/verify-email?token=YOUR_VERIFICATION_TOKEN'
```

#### Query Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `token` | string | Required | Verification token from email |

Response (200 OK)

```
{
  "message": "Email verified successfully"
}
```

#### Important Note

Verification tokens expire after 24 hours. If your token has expired, you can request a new verification email.



3

### User Login

POST/v1/auth/login

After verifying your email, login to receive an access token (JWT). This token will be used to authenticate all subsequent API requests.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/auth/login' \
  --header 'Content-Type: application/json' \
  --data-raw '{
    "email": "john.doe@example.com",
    "password": "SecurePass123!"
  }'
```

#### Request Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `email` | string | Required | Your registered email address |
| `password` | string | Required | Your account password |

Response (200 OK)

```
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAwMDAiLCJleHAiOjE3MDUzOTY4MDB9.xyz...",
  "expires_at": "2026-01-25T11:22:51.205Z",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "john.doe@example.com",
    "email_verified": true,
    "first_name": "John",
    "last_name": "Doe"
  }
}
```

#### Save Your Access Token

Copy the `token` value. You'll need to include it in the Authorization header for all protected endpoints. Store it securely and never share it publicly.

#### Using the Access Token

Include the token in your requests as follows:

`Authorization: Bearer YOUR_ACCESS_TOKEN`



4

### Create a New Project

POST/v1/projects

Projects help you organize your webhooks by application or environment (e.g., Production, Staging, Development). Each project can have multiple webhook endpoints and independent settings.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/projects' \
  --header 'Content-Type: application/json' \
  --header 'Authorization: Bearer YOUR_ACCESS_TOKEN' \
  --data '{
    "name": "My E-commerce App",
    "description": "Production webhook endpoints for order processing"
  }'
```

#### Request Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | Required | Project name |
| `description` | string | Optional | Project description |

Response (201 Created)

```
{
  "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "name": "My E-commerce App",
  "description": "Production webhook endpoints for order processing",
  "api_key": "wf_live_ZUCVSrC6UHudhzFnmxzJFh9exGJ9hWuI",
  "created_at": "2024-01-15T10:35:00Z",
  "updated_at": "2024-01-15T10:35:00Z"
}
```

#### Important: Save Your Project ID

Make note of the project `id` and `api_key`. You'll need it to create webhook endpoints and send webhook events(as `X-Authorization: Bearer PROJECT_API_KEY`).



5

### Create a Webhook Endpoint

POST/v1/projects/{id}/endpoints

A webhook endpoint is the destination URL where WebhookFlow will send your webhook events. You can configure retry settings, filters, and other delivery options for each endpoint.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/projects/7c9e6679-7425-40de-944b-e07fc1f90ae7/endpoints' \
  --header 'Content-Type: application/json' \
  --header 'Authorization: Bearer YOUR_ACCESS_TOKEN' \
  --data '{
    "url": "https://myapp.example.com/webhooks/orders",
    "headers": {
        "Authorization": "Bearer token123"
    }
  }'
```

#### Request Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `url` | string | Required | Destination URL (must be HTTPS) |
| `headers` | object | Required | Headers to be sent to endpoint |

Response (201 Created)

```
{
  "id": "a1b2c3d4-e5f6-4a5b-8c7d-9e0f1a2b3c4d",
  "project_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "url": "https://myapp.example.com/webhooks/orders",
  "headers": {"Authorization": "Bearer token123"},
  "created_at": "2024-01-15T10:40:00Z",
  "updated_at": "2024-01-15T10:40:00Z",
  "is_active": true
}
```

#### Testing Endpoints

For testing purposes, you can use **webhook.site** or **requestbin.com** to create temporary URLs that display incoming webhook data.



6

### Create a Webhook Event

POST/v1/webhooks

Now you're ready to send your first webhook! Create an event and WebhookFlow will deliver it to specified endpoint. The delivery happens asynchronously with automatic retries if the destination endpoint is unavailable.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/webhooks' \
  --header 'Content-Type: application/json' \
  --header 'X-Authorization: Bearer PROJECT_API_KEY' \
  --data '{
    "endpoint_id": "a1b2c3d4-e5f6-4a5b-8c7d-9e0f1a2b3c4d",
    "event_type": "order.created",
    "headers": {
        "X-Request-ID": "req_123456"
    },
    "payload": {
      "order_id": "ORD-12345",
      "customer": {
        "name": "Jane Smith",
        "email": "jane.smith@example.com"
      },
      "total": 59.98,
      "currency": "USD"
    }
  }'
```

#### Request Parameters

| Parameter | Type | Required | Description |
| --- | --- | --- | --- |
| `endpoint_id` | string | Required | Your endpoint ID (UUID) |
| `event_type` | string | Required | Event type identifier |
| `payload` | object | Required | Event data (any valid JSON) |
| `headers` | object | Required | Headers (any valid JSON), may be empty |

Response (201 Created)

```
{
  "data": {
    "can_retry": true,
    "circuit_breaker_state": "closed",
    "endpoint": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "is_active": true,
      "url": "https://api.example.com/webhooks"
    },
    "estimated_delivery_time": "2024-01-15T10:30:05Z",
    "event": {
      "attempts": 0,
      "created_at": "2024-01-15T10:30:00Z",
      "endpoint_id": "550e8400-e29b-41d4-a716-446655440000",
      "event_type": "user.created",
      "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
      "max_attempts": 5,
      "payload": {
        "email": "user@example.com",
        "user_id": 12345
      },
      "project_id": "123e4567-e89b-12d3-a456-426614174000",
      "status": "pending"
    },
    "next_retry_in": "5 seconds"
  },
  "status": "success"
}
```

#### Webhook Event Created!

Your webhook event has been queued for delivery. WebhookFlow will now attempt to deliver this event to endpoint. Save the `id` to track the delivery status.


7

### Check Webhook Delivery Status

GET/v1/webhooks/{id}

Monitor the delivery status of your webhook event. This endpoint provides detailed information about all delivery attempts, including response codes, timing, and any error messages.

cURL RequestCopy

```
curl --location 'https://api.webhookflow.pro/v1/webhooks/f1e2d3c4-b5a6-4c5d-8e7f-1a2b3c4d5e6f' \
  --header 'Authorization: Bearer YOUR_ACCESS_TOKEN'
```

Response (200 OK)

```
{
  "data": {
    "attempts": 1,
    "can_retry": false,
    "delivery_attempts": [\
      {\
        "attempt_number": 1,\
        "attempted_at": "2024-01-15T10:30:05Z",\
        "duration_ms": 245,\
        "http_status_code": 200\
      }\
    ],
    "endpoint": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "url": "https://api.example.com/webhooks"
    },
    "estimated_next_retry": null,
    "event_type": "user.created",
    "id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "payload": {
      "user_id": 12345
    },
    "status": "delivered"
  },
  "status": "success"
}
```

#### Delivery Status Values

- **pending** \- Event is queued for delivery
- **processing** \- Delivery is in progress
- **delivered** \- Successfully delivered
- **failed** \- All retry attempts exhausted

#### Congratulations! 🎉

You've successfully sent and monitored your first webhook event using WebhookFlow! You now understand the complete workflow from registration to delivery tracking.
