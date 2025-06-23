# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ClippingKK API is a Go-based backend service for a clipping/highlight management system. It's built with:

- **Go 1.24+** with modern Go toolchain
- **GraphQL API** using graph-gophers/graphql-go
- **Database ORM**: Ent (Facebook's entity framework for Go)
- **Web Framework**: Gin HTTP framework
- **Database**: PostgreSQL with GORM
- **Cache**: Redis
- **Monitoring**: Uptrace, Sentry, OpenTelemetry
- **Authentication**: JWT, Apple Sign-In, WeChat, GitHub, Web3

## Architecture

The codebase follows a layered architecture:

```
├── main.go              # Application entry point
├── config/              # Configuration management
├── db/                  # Database connection setup
├── ent/                 # Auto-generated Ent ORM code
├── schema/              # GraphQL schema definitions
├── handler/             # HTTP handlers and routes
├── model/               # Business logic and external services
├── worker/              # Background job processing
└── utils/               # Utility functions
```

### Key Components

- **GraphQL Schema**: Defined in `schema/schema.graphql` with type definitions split across `schema/types/`
- **Database Entities**: Defined in `ent/schema/` (User, Clipping, Book, etc.)
- **External Integrations**: Apple/WeChat/GitHub auth, Stripe payments, Notion export
- **Background Workers**: Async processing using worker package

## Development Commands

### Configuration
Copy `config/config.debug.go.example` to `config/config.debug.go` and fill in required values.

### Development
```bash
# Run the application
go run main.go

# The server starts on localhost:19654
# GraphiQL interface: http://localhost:19654/api/v2/graphql
```

### Testing
```bash
# Run tests
go test ./...

# Run specific test
go test ./handler -v
go test ./schema -v
```

### Build
```bash
# Development build
go build -o clippingkk-api main.go

# Production build
make release
```

### Mocks
```bash
# Generate mocks for testing
make do-mock
```

## Code Organization

### GraphQL Resolvers
- Located in `schema/` directory
- Each resolver file corresponds to a GraphQL type
- Business logic is in resolver methods

### Database Access
- Ent ORM auto-generates CRUD operations in `ent/` directory
- Schema definitions in `ent/schema/`
- Database initialization in `db/` and `model/init.go`

### External Services
- Service interfaces and implementations in `model/`
- Mock implementations in `mocks/` for testing
- Authentication services: Apple, WeChat, GitHub, Web3

### Background Jobs
- Worker definitions in `worker/` directory
- Queue processing for exports, notifications, etc.

## Important Patterns

### Authentication Flow
The API supports multiple auth methods:
- Email/password with JWT
- Apple Sign-In (iOS/Web)
- WeChat Mini Program
- GitHub OAuth
- Web3 wallet signatures

### Error Handling
- Uses custom error types in `schema/err.go`
- Sentry integration for error tracking
- Structured logging with logrus

### Testing
- Unit tests use testify/assert
- Integration tests in `handler/` and `schema/`
- Mocks generated with mockery

## Configuration Notes

The app uses environment-based configuration:
- `config.debug.go` for development
- `config.ci.go` for CI/CD
- Runtime config loaded from environment variables

External service credentials are required for:
- Database (PostgreSQL)
- Cache (Redis)
- Monitoring (Uptrace, Sentry)
- Authentication providers
- Payment processing (Stripe)