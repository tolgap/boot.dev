# Chirpy - Twitter-like Social Media API

A RESTful API server built with Go that provides a Twitter-like social media platform where users can post short messages called "chirps".

## Features

- **User Management**: User registration, authentication, and profile updates
- **Authentication**: JWT-based authentication with refresh token support
- **Chirps**: Create, read, and delete short messages (similar to tweets)
- **Premium Upgrades**: Webhook integration for upgrading users to premium (Chirpy Red)
- **Secure Password Storage**: Passwords hashed using Argon2id
- **PostgreSQL Database**: Persistent data storage with SQLC for type-safe queries

## Tech Stack

- **Language**: Go 1.25.5
- **Database**: PostgreSQL
- **Authentication**: JWT tokens with refresh token rotation
- **Password Hashing**: Argon2id
- **SQL Generation**: sqlc
- **HTTP Router**: Go standard library `net/http`

## Project Structure

```
myserver/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── sqlc.yaml              # SQLC configuration
├── index.html             # Static frontend file
├── auth/                  # Authentication handlers
├── chirps/                # Chirp CRUD handlers
├── users/                 # User management handlers
├── webhook/               # Webhook handlers (payment provider)
├── config/                # API configuration
├── response/              # HTTP response utilities
├── internal/
│   ├── auth/             # Auth utilities (JWT, password, API keys)
│   └── database/         # SQLC generated database code
└── sql/
    ├── queries/          # SQL queries for SQLC
    └── schema/           # Database migrations
```

## API Endpoints

### Health Check

- `GET /api/healthz` - Health check endpoint

### Users

- `POST /api/users` - Create a new user
- `PUT /api/users` - Update user information (requires authentication)

### Authentication

- `POST /api/login` - Login and receive JWT + refresh token
- `POST /api/refresh` - Refresh access token using refresh token
- `POST /api/revoke` - Revoke a refresh token

### Chirps

- `GET /api/chirps` - List all chirps (supports `?author_id=` and `?sort=` query params)
- `GET /api/chirps/{chirpID}` - Get a specific chirp
- `POST /api/chirps` - Create a new chirp (requires authentication)
- `DELETE /api/chirps/{chirpID}` - Delete a chirp (requires authentication)

### Admin

- `GET /admin/metrics` - View server metrics
- `POST /admin/reset` - Reset database (development only)

### Webhooks

- `POST /api/polka/webhooks` - Handle premium upgrade events from payment provider

## Setup

### Prerequisites

- Go 1.25.5 or later
- PostgreSQL database
- Environment variables configured

### Environment Variables

Create a `.env` file in the root directory:

```env
DB_URL=postgres://username:password@localhost:5432/dbname?sslmode=disable
JWT_SECRET=your-secret-key-here
POLKA_KEY=your-webhook-api-key-here
```

### Installation

1. Clone the repository
2. Install dependencies:

   ```bash
   go mod download
   ```

3. Set up the database migrations:

   ```bash
   # Install goose for migrations
   go install github.com/pressly/goose/v3/cmd/goose@latest

   # Run migrations
   cd sql/schema
   goose postgres "your-connection-string" up
   ```

4. Generate database code with SQLC:

   ```bash
   sqlc generate
   ```

5. Run the server:
   ```bash
   go run .
   ```

The server will start on `http://localhost:8080`

## Database Schema

### Users Table

- `id` (UUID, Primary Key)
- `email` (VARCHAR, Unique)
- `hashed_password` (TEXT)
- `is_chirpy_red` (BOOLEAN) - Premium user flag
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### Chirps Table

- `id` (UUID, Primary Key)
- `body` (TEXT) - The chirp content
- `user_id` (UUID, Foreign Key to Users)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### Refresh Tokens Table

- `token` (TEXT, Primary Key)
- `user_id` (UUID, Foreign Key to Users)
- `expires_at` (TIMESTAMP)
- `revoked_at` (TIMESTAMP, Nullable)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

## Authentication Flow

1. **Registration**: User creates account with email and password
2. **Login**: Returns JWT access token (expires in 1 hour) and refresh token (expires in 60 days)
3. **API Requests**: Include JWT in `Authorization: Bearer <token>` header
4. **Token Refresh**: Use refresh token to get new access token when expired
5. **Logout**: Revoke refresh token to invalidate session

## Development

### Running Tests

```bash
go test ./...
```

### Generating SQLC Code

After modifying SQL queries:

```bash
sqlc generate
```

## Security Features

- Passwords hashed with Argon2id (memory-hard hashing algorithm)
- JWT tokens for stateless authentication
- Refresh token rotation for enhanced security
- API key authentication for webhooks
- SQL injection protection via parameterized queries (SQLC)

## License

This project is part of the Boot.dev curriculum.
