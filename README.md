# Wekomerz Backend API

A real-time order management system that integrates with WhatsApp for incoming orders, featuring Kanban-style status management, live chat, loyalty points system, and administrative utilities.

## Technology Stack

- **Language**: Go 1.21+
- **Framework**: Echo v4
- **ORM**: GORM v2
- **Database**: PostgreSQL 15+
- **Authentication**: JWT (JSON Web Token)
- **Configuration**: godotenv

## Project Structure

```
backend-base/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   │   └── config.go
│   ├── domain/
│   │   ├── entity/              # Domain entities
│   │   └── repository/          # Repository interfaces
│   ├── usecase/                 # Business logic layer
│   │   ├── auth_usecase.go
│   │   └── user_usecase.go
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/           # HTTP handlers
│   │       │   ├── auth_handler.go
│   │       │   └── user_handler.go
│   │       └── middleware/       # HTTP middleware
│   │           └── jwt_middleware.go
│   └── infrastructure/
│       └── database/
│           ├── database.go
│           └── user_repository_impl.go
├── pkg/
│   ├── response/
│   │   └── response.go          # Response helpers
│   └── utils/
│       ├── jwt.go               # JWT utilities
│       ├── password.go           # Password utilities
│       └── validator.go         # Validation utilities
├── migrations/                   # Database migrations
│   └── 000001_create_users.sql
├── seeders/                     # Database seeders
│   └── user_seeder.go
├── .env.example                 # Environment example
├── .env.development            # Development environment
├── .env.production             # Production environment
├── go.mod                      # Go module definition
└── Makefile                    # Build and run commands
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 15 or higher
- psql command-line tool

### Installation

1. Clone the repository:
```bash
cd /Users/jonsnow/Jonsnow/jon-product/backend-base
```

2. Install dependencies:
```bash
make deps
```

3. Set up environment:
```bash
make env
```

4. Edit `.env.development` with your database credentials:
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=wekomerz_dev
```

5. Run migrations:
```bash
psql -h localhost -U postgres -d wekomerz_dev -f migrations/000001_create_users.sql
```

6. Run seeder:
```bash
go run seeders/user_seeder.go
```

7. Run the application:
```bash
make run-dev
```

## Available Commands

### Development
```bash
make help              # Show all available commands
make deps              # Download all dependencies
make run-dev           # Run in development mode
make run-prod          # Run in production mode
make dev               # Run with hot reload (requires air)
```

### Build & Test
```bash
make build             # Build application binary
make build-linux       # Build for Linux
make build-mac         # Build for macOS
make build-win         # Build for Windows
make test              # Run all tests
make test-coverage     # Run tests with coverage report
make clean             # Clean build artifacts
```

### Code Quality
```bash
make fmt               # Format code
make lint              # Run golangci-lint
make check             # Run all code quality checks
make install-tools     # Install development tools
```

### Database
```bash
make migrate-up        # Run all database migrations
make migrate-down      # Rollback last migration
make migrate-fresh     # Drop all tables and run fresh migrations
make seed              # Run database seeders
make migrate-seed      # Run migrations AND seeders
```

### Docker (Optional)
```bash
make docker-build      # Build Docker image
make docker-run        # Run Docker container
make docker-compose-up # Start Docker Compose
make docker-compose-down # Stop Docker Compose
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh access token

### Users (Protected)
- `GET /api/v1/users` - List all users
- `GET /api/v1/users/:id` - Get user by ID
- `POST /api/v1/users` - Create new user
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user

### File Upload (Protected)
- `POST /api/v1/files/upload` - Upload file from base64 string
- `GET /api/v1/files/:file_path` - Get file information
- `GET /files/:file_path` - Serve file (public access)

### Health Check
- `GET /` - API health check (shows active API versions)

## Authentication

All protected endpoints require a JWT token in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

### Default Users

After running the seeder, you can login with:

**Admin User:**
- Email: `admin@wekomerz.com`
- Password: `password123!`

**Staff User:**
- Email: `staff@wekomerz.com`
- Password: `password123!`

## Environment Variables

| Variable | Description | Default |
|----------|-------------|----------|
| `APP_PORT` | Server port | 8080 |
| `APP_NAME` | Application name | Wekomerz API |
| `APP_ENV` | Environment | development |
| `DB_HOST` | Database host | localhost |
| `DB_PORT` | Database port | 5432 |
| `DB_USER` | Database user | postgres |
| `DB_PASSWORD` | Database password | - |
| `DB_NAME` | Database name | wekomerz |
| `DB_SSLMODE` | Database SSL mode | disable |
| `JWT_SECRET` | JWT secret key | - |
| `JWT_ACCESS_EXPIRY` | Access token expiry | 15m |
| `JWT_REFRESH_EXPIRY` | Refresh token expiry | 168h |
| `API_VERSIONS` | Active API versions (comma-separated) | v1 |
| `DEFAULT_API_VERSION` | Default API version | v1 |
| `UPLOAD_DIR` | Directory for uploaded files | ./uploads |
| `MAX_FILE_SIZE` | Maximum file size in bytes | 10485760 (10MB) |
| `ALLOWED_FILE_TYPES` | Allowed MIME types (comma-separated) | image/jpeg,image/png,image/gif,application/pdf |

## Clean Architecture

This project follows Clean Architecture principles:

1. **Domain Layer**: Contains business entities and repository interfaces
2. **Usecase Layer**: Contains application business rules
3. **Delivery Layer**: Handles HTTP requests and responses
4. **Infrastructure Layer**: Implements repository interfaces and external dependencies

## Development Workflow

1. Create entity in `internal/domain/entity/`
2. Create repository interface in `internal/domain/repository/`
3. Implement repository in `internal/infrastructure/database/`
4. Create usecase in `internal/usecase/`
5. Create handler in `internal/delivery/http/handler/`
6. Register routes in `cmd/server/main.go`

## Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

## API Versioning

This project supports multiple API versions that can be managed through environment variables.

### Version Control

Set active API versions in your environment file:

```bash
# Single version
API_VERSIONS=v1
DEFAULT_API_VERSION=v1

# Multiple versions (for gradual rollout)
API_VERSIONS=v1,v2
DEFAULT_API_VERSION=v1

# Switch default version
DEFAULT_API_VERSION=v2
```

### Versioning Strategy

The API uses URI-based versioning:

```
/api/v1/users    -> Version 1 endpoints
/api/v2/users    -> Version 2 endpoints (future)
```

### Benefits

- **Gradual Rollout**: Support multiple versions simultaneously
- **Backward Compatibility**: Old clients can use v1 while new clients use v2
- **Easy Migration**: Switch default version without breaking changes
- **Version Deprecation**: Remove old versions when ready

## File Upload

This project supports file uploads from base64 encoded strings.

### Upload Endpoint

```bash
POST /api/v1/files/upload
Content-Type: application/json
Authorization: Bearer <token>

{
  "filename": "profile.jpg",
  "base64_data": "iVBORw0KGgoAAAANSUhEUgAAAA...",
  "category": "images"
}
```

### Response

```json
{
  "success": true,
  "message": "File uploaded successfully",
  "data": {
    "filename": "profile-1234567890.jpg",
    "file_path": "images/profile-1234567890.jpg",
    "url": "http://localhost:8080/files/images/profile-1234567890.jpg",
    "size": 67,
    "mime_type": "image/jpeg"
  }
}
```

### Access Files

Files are publicly accessible via:

```
GET http://localhost:8080/files/images/profile-1234567890.jpg
```

### Security Features

- **Base64 Validation**: Ensures valid base64 encoding
- **File Size Limits**: Prevents large uploads (default: 10MB)
- **Type Validation**: Only allows specific MIME types
- **Filename Sanitization**: Prevents path traversal attacks
- **Unique Filenames**: Uses timestamps to prevent overwrites

### Storage Structure

```
uploads/
├── images/
│   └── profile-1234567890.jpg
└── documents/
    └── report-1234567891.pdf
```

## License

MIT