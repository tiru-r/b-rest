# B-Rest API

A simple REST API server written in Go that provides a hello-world endpoint with name validation.

## Features

- HTTP server with graceful shutdown
- Name validation (accepts names starting with A-M only)
- Request timeouts and proper error handling

## How to Run the Application

### Prerequisites
- Go 1.24.1 or later

### Running the Server
```bash
go run .
```

The server will start on port 8080 and log startup information in JSON format.

### API Endpoint
- **GET** `/hello-world?name=<name>`
  - Returns a greeting message for valid names (starting with A-M)
  - Returns error for invalid names or missing name parameter

#### Example Requests
```bash
# Valid request
curl "http://localhost:8080/hello-world?name=Alice"
# Response: {"message":"Hello Alice"}

# Invalid request (name starts after M)
curl "http://localhost:8080/hello-world?name=Nancy"
# Response: {"error":"Name must start with A-M"}

# Missing name parameter
curl "http://localhost:8080/hello-world"
# Response: {"error":"Name parameter is required"}
```

## How to Run the Tests

### Run all tests
```bash
go test
```

### Run tests with verbose output
```bash
go test -v
```

### Run specific test functions
```bash
# Run only the main handler tests
go test -run TestHelloHandler

# Run helper function tests
go test -run TestHelperFunctions
```

## Assumptions Made

1. **Name Validation**: Only ASCII letters A-M (case-insensitive) are considered valid starting characters.

2. **Input Sanitization**: Leading and trailing whitespace in the name parameter is automatically trimmed.