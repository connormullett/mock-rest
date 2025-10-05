# Mock REST API

A flexible, configuration-driven mock REST API server built with Go. Define your endpoints in a JSON configuration file and spin up a fully functional REST API server with dynamic templating support.

## Features

- 🚀 **Quick Setup** - Define endpoints in a simple JSON configuration file
- 🎯 **Dynamic Templating** - Use Go templates to inject URL params, query strings, and request body data into responses
- 🔧 **Full HTTP Method Support** - GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS
- 📝 **Custom Status Codes** - Define HTTP status codes per endpoint
- 🎨 **Pretty JSON Responses** - Automatically formatted, indented JSON output
- ⚙️ **Configurable Host & Port** - Set custom host and port in your configuration

## Installation

### Prerequisites

- Go 1.25.1 or higher

### Build from Source

```bash
git clone https://github.com/connormullett/mock-rest.git
cd mock-rest
go build -o mock-rest
```

## Usage

### Basic Usage

Create a configuration file (e.g., `endpoints.json`) and run:

```bash
./mock-rest endpoints.json
```

The server will start on `127.0.0.1:8080` by default (or the host/port specified in your config).

### Configuration File Structure

```json
{
  "host": "127.0.0.1",
  "port": 8080,
  "endpoints": [
    {
      "method": "GET",
      "path": "/api/users",
      "response": {
        "users": [
          {"id": 1, "name": "John Doe"},
          {"id": 2, "name": "Jane Smith"}
        ]
      },
      "statusCode": 200
    }
  ]
}
```

#### Configuration Options

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `host` | string | No | `127.0.0.1` | The host address to bind the server to |
| `port` | integer | No | `8080` | The port number to run the server on |
| `endpoints` | array | Yes | - | Array of endpoint definitions |

#### Endpoint Options

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `method` | string | Yes | - | HTTP method (GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS) |
| `path` | string | Yes | - | The URL path (supports Gin path parameters like `:id`) |
| `response` | object/array | Yes | - | The response body (supports templating) |
| `statusCode` | integer | No | `200` | HTTP status code to return |

## Dynamic Templating

Mock REST API supports Go template syntax in your response definitions, allowing you to create dynamic responses based on:

- **URL Parameters** - Access via `{{.Params.paramName}}`
- **Query Parameters** - Access via `{{.Query.Get "paramName"}}`
- **Request Body** - Access via `{{.Body.fieldName}}`

### Template Examples

#### URL Parameters

```json
{
  "method": "GET",
  "path": "/users/:id",
  "response": {
    "id": "{{.Params.id}}",
    "name": "User {{.Params.id}}",
    "email": "user{{.Params.id}}@example.com"
  },
  "statusCode": 200
}
```

Request: `GET /users/42`

Response:
```json
{
  "id": "42",
  "name": "User 42",
  "email": "user42@example.com"
}
```

#### Query Parameters

```json
{
  "method": "GET",
  "path": "/search",
  "response": {
    "query": "{{index .Query \"q\" 0}}",
    "results": []
  },
  "statusCode": 200
}
```

Request: `GET /search?q=golang`

Response:
```json
{
  "query": "golang",
  "results": []
}
```

#### Request Body

```json
{
  "method": "POST",
  "path": "/users",
  "response": {
    "message": "User created",
    "username": "{{.Body.username}}",
    "email": "{{.Body.email}}"
  },
  "statusCode": 201
}
```

Request: 
```bash
POST /users
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com"
}
```

Response:
```json
{
  "message": "User created",
  "username": "johndoe",
  "email": "john@example.com"
}
```

## Example Configuration

See `examples/` directory


## Use Cases

- **Frontend Development** - Develop UI without waiting for backend APIs
- **Testing** - Create predictable API responses for integration tests
- **Prototyping** - Quickly mock out API designs and test client integrations
- **Demos** - Showcase applications without complex backend setup
- **API Documentation** - Provide working examples of API responses

## Development

### Building

```bash
go build -o mock-rest
```

### Running in Development

```bash
go run main.go endpoints.json
```

## Dependencies

- [Gin Web Framework](https://github.com/gin-gonic/gin) - HTTP web framework
- [Cobra](https://github.com/spf13/cobra) - CLI framework

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is open source and available under the MIT License.

## Author

Connor Mullett

## Roadmap

Future enhancements being considered:

- [ ] Support for response delays/latency simulation
- [ ] Request/response logging
- [ ] CORS configuration
- [ ] TLS/HTTPS support
- [ ] Middleware support
- [ ] YAML configuration format
- [ ] Response randomization/cycling
- [ ] Request validation rules
- [ ] Built-in response templates library
