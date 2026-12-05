# Clients

This directory contains HTTP clients responsible for communicating with external REST APIs and third-party services.

Each client encapsulates the HTTP communication logic required to interact with an external service, including request construction, authentication, headers, timeout configuration, response handling, and error handling.

## Purpose

- Centralize HTTP communication with external services.
- Separate external API integration logic from business logic.
- Provide reusable HTTP clients across the application.
- Standardize request and response handling.
- Simplify maintenance when external API specifications change.

## Directory Structure

```text
clients/
├── weather/
│   ├── client.go
│   └── types.go
├── payment/
│   ├── client.go
│   └── types.go
└── README.md
```

## Responsibilities

Each external API client should handle:

- **HTTP Requests:** Perform GET, POST, PUT, PATCH, and DELETE requests.
- **Authentication:** Handle API keys, bearer tokens, or other authentication mechanisms.
- **Headers:** Configure content types and required HTTP headers.
- **Timeouts:** Configure request timeouts.
- **Response Handling:** Parse and deserialize API responses.
- **Error Handling:** Handle HTTP errors, network failures, and invalid responses.

## Usage Example

Example of an HTTP client communicating with an external Weather API:

```go
package weather

import (
    "net/http"
    "time"
)

type Client struct {
    httpClient *http.Client
    baseURL    string
    apiKey     string
}

func NewClient(baseURL, apiKey string) *Client {
    return &Client{
        httpClient: &http.Client{
            Timeout: 10 * time.Second,
        },
        baseURL: baseURL,
        apiKey:  apiKey,
    }
}
```

## Guidelines

1. Create a separate package for each external API or service.
2. Keep HTTP communication logic inside the respective client package.
3. Do not place application business logic inside clients.
4. Reuse configured HTTP clients instead of creating a new `http.Client` for every request.
5. Keep request and response structures close to their respective API clients.
6. Handle errors explicitly and return meaningful errors to the calling application.
7. Store API credentials and configuration in environment variables or application configuration, never hardcode sensitive values.

## Scope

This directory is intended exclusively for outbound HTTP communication with external services.

It should not contain:

- Internal application business logic.
- Database queries or repository implementations.
- HTTP handlers for incoming application requests.
- Application-specific service orchestration.