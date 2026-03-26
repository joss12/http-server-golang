# Go HTTP Server (No Framework)

A HTTP server built in Go using only the standard library.

This project focuses on **understanding how HTTP really works**: request handling, middleware, JSON validation, and resilient outbound API calls — without relying on frameworks.

---

## 🚀 Features

- HTTP server using `net/http`
- REST-style endpoints
- Structured JSON responses
- Strict request validation (`DisallowUnknownFields`)
- Middleware (logging + request ID)
- Query parameter filtering
- Proper HTTP status codes
- Graceful shutdown
- External API integration with:
  - Timeout
  - Retry (exponential backoff)
  - Error classification

---

## 📂 Structure

.
├── main.go
├── handlers.go
├── middleware.go
├── response.go
└── client.go

---

## 🛠️ Endpoints

### Health check
GET /healthz

### Users
GET /users  
GET /users?name=Eddy  
POST /users  

Create user:
{
  "name": "Neo"
}

Responses:
- 201 Created
- 400 Bad Request
- 409 Conflict

---

### External Quote
GET /quote

Fetches data from an external API with retry + timeout handling.

---

## 🧪 Commands

curl http://localhost:8088/healthz

curl http://localhost:8088/users

curl -X POST http://localhost:8088/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Neo"}'

curl "http://localhost:8088/users?name=Neo"

curl http://localhost:8088/quote

---

## ⚙️ Run

go run .

Server:
http://localhost:8088

---

## 🧠 Purpose:

- Understanding of HTTP in Go
- Middleware design (logging, request tracing)
- Safe shared state with `sync.Mutex`
- Clean separation of concerns
- Reliable external API handling

---

