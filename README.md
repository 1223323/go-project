# User Management API

A RESTful API built with Go (Golang) for managing users with date of birth and dynamic age calculation.

## 🏗️ Architecture

This project follows a clean, layered architecture:

```
├── cmd/server/          # Application entry point
├── config/              # Configuration management
├── db/
│   ├── migrations/      # SQL migration files
│   ├── queries/         # SQL queries for SQLC
│   └── sqlc/           # Generated database access code
├── internal/
│   ├── handler/        # HTTP request handlers
│   ├── middleware/     # HTTP middleware (logging, request ID, etc.)
│   ├── models/         # Request/Response DTOs and business models
│   ├── repository/     # Database access layer
│   ├── routes/         # Route definitions
│   ├── service/        # Business logic layer
│   └── logger/         # Logging utilities
```

## 🛠️ Tech Stack

- **[Go 1.21](https://golang.org/)** - Programming language
- **[GoFiber](https://gofiber.io/)** - Web framework
- **[PostgreSQL](https://www.postgresql.org/)** - Database
- **[SQLC](https://sqlc.dev/)** - Type-safe SQL code generation
- **[Uber Zap](https://github.com/uber-go/zap)** - Structured logging
- **[go-playground/validator](https://github.com/go-playground/validator)** - Input validation
- **[Docker](https://www.docker.com/)** - Containerization

## 📋 Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Make (optional, for convenience)
- SQLC (optional, only if modifying queries)

## 🚀 Quick Start

### Option 1: Using Docker Compose (Recommended)

1. **Clone the repository**
   ```bash
   git clone https://github.com/jashchauhan/go-project.git
   cd go-project
   ```

2. **Start the services**
   ```bash
   docker-compose up -d
   ```

3. **Run migrations**
   ```bash
   make migrate-up
   # Or manually:
   docker exec -i user_api_postgres psql -U postgres -d userdb < db/migrations/001_create_users_table.up.sql
   ```

4. **The API is now running at** `http://localhost:3000`

### Option 2: Local Development

1. **Start PostgreSQL**
   ```bash
   docker-compose up -d postgres
   ```

2. **Run migrations**
   ```bash
   make migrate-up
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Run the application**
   ```bash
   go run cmd/server/main.go
   # Or use Make:
   make run
   ```

## 📡 API Endpoints

### Health Check
```http
GET /health
```

**Response:**
```json
{
  "status": "ok"
}
```

---

### Create User
```http
POST /users
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response:** `201 Created`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### Get User by ID
```http
GET /users/:id
```

**Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

---

### List All Users
```http
GET /users?page=1&limit=10
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 10, max: 100)

**Response:** `200 OK`
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 34
  },
  {
    "id": 2,
    "name": "Bob",
    "dob": "1985-03-15",
    "age": 39
  }
]
```

---

### Update User
```http
PUT /users/:id
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response:** `200 OK`
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

---

### Delete User
```http
DELETE /users/:id
```

**Response:** `204 No Content`

---

## 🧪 Testing the API

### Using cURL

**Create a user:**
```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "dob": "1995-07-20"}'
```

**Get a user:**
```bash
curl http://localhost:3000/users/1
```

**List users:**
```bash
curl "http://localhost:3000/users?page=1&limit=10"
```

**Update a user:**
```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Jane Doe", "dob": "1996-08-15"}'
```

**Delete a user:**
```bash
curl -X DELETE http://localhost:3000/users/1
```

## 🔧 Configuration

The application can be configured using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `3000` | Server port |
| `SERVER_HOST` | `0.0.0.0` | Server host |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | `postgres` | Database password |
| `DB_NAME` | `userdb` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode |

Copy `.env.example` to `.env` and modify as needed:
```bash
cp .env.example .env
```

## 🎯 Features

### ✅ Implemented
- [x] RESTful API with CRUD operations
- [x] Dynamic age calculation from date of birth
- [x] Input validation with descriptive error messages
- [x] Structured logging with request IDs
- [x] Request ID injection for traceability
- [x] Request duration logging
- [x] Pagination support for list endpoint
- [x] Docker support with docker-compose
- [x] Database migrations
- [x] Graceful shutdown
- [x] Type-safe database queries with SQLC
- [x] Clean architecture with layered design

### 📚 Database Schema

**Users Table:**
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 📦 Project Commands

Use `make help` to see all available commands:

```bash
make help          # Show available commands
make build         # Build the application
make run           # Run the application locally
make test          # Run tests
make docker-up     # Start Docker containers
make docker-down   # Stop Docker containers
make migrate-up    # Run database migrations
make migrate-down  # Rollback migrations
make dev           # Start full dev environment
make clean         # Clean build artifacts
```

## 🏃 Development Workflow

1. **Make code changes** in your editor
2. **Format code:**
   ```bash
   make fmt
   ```
3. **Run tests:**
   ```bash
   make test
   ```
4. **Run locally:**
   ```bash
   make dev
   ```

## 🔍 Logging

The application uses Uber Zap for structured logging. Each request is logged with:
- Request ID (for tracing)
- HTTP method
- Request path
- Client IP
- Response status
- Request duration

Example log output:
```json
{
  "level": "info",
  "timestamp": "2024-01-15T10:30:45.123Z",
  "msg": "request completed",
  "request_id": "abc-123-def",
  "method": "GET",
  "path": "/users/1",
  "status": 200,
  "duration": "15ms"
}
```

## 🐛 Troubleshooting

**Database connection failed:**
- Ensure PostgreSQL is running: `docker ps`
- Check database credentials in `.env` file
- Verify migrations ran successfully: `make migrate-up`

**Port already in use:**
- Change `SERVER_PORT` in `.env` file
- Or stop the process using port 3000: `lsof -ti:3000 | xargs kill`

**SQLC errors:**
- Install SQLC: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- Regenerate code: `make sqlc`

## 📝 Code Generation

If you modify SQL queries in `db/queries/`, regenerate the code:

```bash
sqlc generate
# Or:
make sqlc
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is open source and available under the MIT License.

## 👤 Author

**Jash Chauhan**

- GitHub: [@jashchauhan](https://github.com/jashchauhan)

## 🙏 Acknowledgments

- GoFiber community for the excellent framework
- SQLC for type-safe database access
- Uber for the Zap logging library
