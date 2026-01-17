# Gator - RSS Feed Aggregator

A command-line RSS feed aggregator built in Go that allows users to follow and browse RSS feeds from multiple sources.

## Features

- **User Management**: Register and login with persistent user sessions
- **Feed Management**: Add, list, and follow RSS feeds
- **Feed Aggregation**: Automatically fetch and store posts from RSS feeds at configurable intervals
- **Post Browsing**: Browse posts from feeds you follow, with pagination support
- **Multi-user Support**: Each user has their own feed follows and can browse their personalized feed

## Prerequisites

- Go 1.25.5 or later
- PostgreSQL database
- [goose](https://github.com/pressly/goose) for database migrations (optional, for setup)

## Installation

1. Clone the repository:

```bash
git clone <repository-url>
cd blog
```

2. Install dependencies:

```bash
go mod download
```

3. Set up your database and run migrations (ensure PostgreSQL is running):

```bash
cd sql/schema
goose postgres <your-connection-string> up
cd ../..
```

4. Create a configuration file at `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

## Usage

The application uses a command-based CLI interface. All commands follow the pattern:

```bash
go run . <command> [arguments...]
```

### Available Commands

#### User Management

- **register** - Create a new user account

  ```bash
  go run . register <username>
  ```

- **login** - Switch to an existing user

  ```bash
  go run . login <username>
  ```

- **users** - List all registered users

  ```bash
  go run . users
  ```

- **reset** - Clear all data from the database
  ```bash
  go run . reset
  ```

#### Feed Management

- **addfeed** - Add a new RSS feed (requires login)

  ```bash
  go run . addfeed <feed-name> <feed-url>
  ```

- **feeds** - List all feeds in the system
  ```bash
  go run . feeds
  ```

#### Following Feeds

- **follow** - Follow an RSS feed (requires login)

  ```bash
  go run . follow <feed-url>
  ```

- **following** - List all feeds you're following (requires login)

  ```bash
  go run . following
  ```

- **unfollow** - Unfollow a feed (requires login)
  ```bash
  go run . unfollow <feed-url>
  ```

#### Browsing Posts

- **browse** - View posts from feeds you follow (requires login)
  ```bash
  go run . browse [limit]
  ```
  Default limit is 2 posts if not specified.

#### Feed Aggregation

- **agg** - Start the RSS feed aggregator

  ```bash
  go run . agg <duration>
  ```

  Example: `go run . agg 1m` fetches feeds every 1 minute

  The aggregator runs continuously and fetches posts from all feeds at the specified interval.

## Project Structure

```
blog/
├── main.go                      # Application entry point
├── commands.go                  # Command registration and execution
├── cli_command.go               # Command structure definition
├── cli_state.go                 # Application state management
├── *_handler.go                 # Command handler implementations
├── logged_in_middleware.go      # Authentication middleware
├── rss.go                       # RSS feed fetching and parsing
├── internal/
│   ├── config/
│   │   └── config.go           # Configuration file management
│   └── database/
│       ├── db.go               # Database connection
│       ├── models.go           # Generated database models
│       └── *.sql.go            # Generated SQL query functions
└── sql/
    ├── queries/                # SQL query definitions
    │   ├── users.sql
    │   ├── feeds.sql
    │   ├── feed_follows.sql
    │   └── posts.sql
    └── schema/                 # Database migrations
        ├── 20260117174933_users.sql
        ├── 20260117194216_feeds.sql
        ├── 20260117204008_feed_follows.sql
        ├── 20260117215349_last_fetched_at.sql
        └── 20260117221600_posts.sql
```

## Database Schema

The application uses PostgreSQL with the following main tables:

- **users** - User accounts
- **feeds** - RSS feed sources
- **feed_follows** - User-feed relationships
- **posts** - Aggregated posts from RSS feeds

SQL queries are managed using [sqlc](https://sqlc.dev/) for type-safe database access.

## Architecture

The application follows a clean architecture pattern:

- **CLI Layer**: Command-line interface handling user input
- **Handler Layer**: Business logic for each command
- **Database Layer**: Generated type-safe database queries using sqlc
- **Config Layer**: Configuration file management

### Key Components

- **Command System**: Extensible command registration system with middleware support
- **Authentication**: Simple user authentication using config file storage
- **RSS Parser**: Custom RSS feed parser with context support
- **Feed Aggregator**: Concurrent feed fetching with configurable intervals

## Dependencies

- `github.com/google/uuid` - UUID generation for database records
- `github.com/lib/pq` - PostgreSQL driver for Go

## Development

### Regenerating Database Code

If you modify SQL queries or schema:

```bash
sqlc generate
```

### Adding New Commands

1. Create a handler function in a new file (e.g., `mycommand_handler.go`)
2. Register the command in [main.go](main.go)
3. Optionally apply middleware like `middlewareLoggedIn` for authenticated commands

## License

This project is part of the Boot.dev curriculum.
