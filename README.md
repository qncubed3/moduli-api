# QNCubed3 Mathematical API

A Go API built with Gin framework for serving mathematical structures related to moduli spaces.

## Endpoints

All endpoints accept query parameters `g` (genus) and `n` (number of marked points).

### 1. Masur-Veech Volume
```
GET /masur_veech?g=2&n=3
```

Returns Masur-Veech volume data for the given genus and marked points.

**Example Response:**
```json
{
  "genus": 2,
  "marked_points": 3,
  "volume": 21.99113,
  "description": "Masur-Veech volume for moduli space"
}
```

### 2. Stable Graph
```
GET /stable_graph?g=1&n=2
```

Returns stable graph structure for the given parameters.

**Example Response:**
```json
{
  "genus": 1,
  "marked_points": 2,
  "vertices": 3,
  "edges": [[0,1], [1,2]],
  "automorphisms": 1
}
```

### 3. Kontsevich Polynomial
```
GET /kontsevich_poly?g=1&n=1
```

Returns Kontsevich polynomial coefficients.

**Example Response:**
```json
{
  "genus": 1,
  "marked_points": 1,
  "coefficients": [0.5, 1.0, 1.5],
  "degree": 2
}
```

### 4. Health Check
```
GET /health
```

Returns server health status.

## Installation & Running

### Prerequisites
- Go 1.21 or higher

### Steps

1. **Install dependencies:**
```bash
go mod download
```

2. **Run the server:**
```bash
go run main.go
```

The server will start on `http://localhost:8080`

3. **Test the endpoints:**
```bash
# Test Masur-Veech
curl "http://localhost:8080/masur_veech?g=2&n=3"

# Test Stable Graph
curl "http://localhost:8080/stable_graph?g=1&n=2"

# Test Kontsevich Polynomial
curl "http://localhost:8080/kontsevich_poly?g=1&n=1"

# Health check
curl "http://localhost:8080/health"
```

## Building for Production

### Build binary:
```bash
go build -o qncubed3-api
```

### Run the binary:
```bash
./qncubed3-api
```

## Deployment

### Option 1: Fly.io
```bash
# Install flyctl
curl -L https://fly.io/install.sh | sh

# Login
flyctl auth login

# Launch app
flyctl launch

# Deploy
flyctl deploy
```

### Option 2: Docker
Create a `Dockerfile`:
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o main .

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

Build and run:
```bash
docker build -t qncubed3-api .
docker run -p 8080:8080 qncubed3-api
```

## Customizing the Data

The current implementation uses placeholder mathematical computations. To add your actual data:

1. Create JSON files in a `data/` directory with your mathematical structures
2. Modify the handler functions to read from these files
3. Or implement the actual mathematical computations in the handler functions

## Error Handling

The API returns appropriate HTTP status codes:
- `200 OK` - Successful request
- `400 Bad Request` - Invalid parameters (non-numeric g or n)

## License

MIT
