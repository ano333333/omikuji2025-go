# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

おみくじ予約システム (Omikuji Reservation System) - A Go backend server for a fortune-telling reservation system with LLM-powered fortune generation. Users create reservations with custom questions (up to 64 characters) via REST API, which are queued and processed asynchronously using Ollama for generating personalized fortunes.

## Build and Development Commands

### Environment Setup
```bash
# Enter Nix development environment
nix develop

# Or use direnv (if configured)
direnv allow
```

### Running the Server
```bash
# Run via Nix
nix run .

# Run directly with Go
go run .

# Build binary
go build
./omikuji2025-go
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests in a specific package
go test ./internal/handlers
```

### Database Operations
```bash
# Run migration on development database
sqlite3 db/dev/omikuji.db < db/migrations/001_create_reservations_table.sql

# Check database schema
sqlite3 db/dev/omikuji.db ".schema"

# View reservations
sqlite3 db/dev/omikuji.db "SELECT * FROM reservations;"
```

## Architecture

### Core Request Flow

**Reservation Creation (POST /api/reservation)**
1. Handler (`main.go:makeCreateReservationHandler`) validates HTTP method and decodes JSON body
2. Extract client IP from X-Forwarded-For header or RemoteAddr
3. Business logic (`internal/handlers/post_reservation.go:PostReservation`) validates user_input (required, max 64 chars)
4. Check rate limit: if client IP has 2+ pending (waiting/generating) reservations, return 429
5. Generate UUID and create reservation with client_ip
6. Repository (`internal/database/sqlite_repository.go`) inserts record with status "waiting", user_input, and client_ip
7. Returns UUID to client

**Background Worker Processing**
1. Worker (`internal/worker/worker.go`) polls database every 2 seconds
2. Cancels stale waiting reservations (>1 minute without polling) by updating status to 'canceled'
3. Finds oldest waiting reservation (by created_at)
4. Atomically transitions to 'generating' using `TryStartProcessing`
5. Calls `processor.ProcessReservation` with Ollama client
6. Processor (`internal/processor/processor.go`) loads template, appends user_input as user message, calls Ollama, parses JSON result, updates DB in transaction
7. Updates reservation to 'completed' or 'error'

**Reservation Status Check (GET /api/reservation/:uuid)** - Read-only
1. Handler (`main.go:makeReservationHandler`) extracts UUID from path
2. Business logic (`internal/handlers/get_reservation.go:GetReservation`) retrieves reservation
3. Updates last_get_at timestamp if status is 'waiting'
4. Calculates and returns queue_position for waiting reservations
5. Returns current status (waiting, generating, completed, canceled, or error)

### Key Architectural Patterns

**Queue Management**: Queue position calculated dynamically by counting earlier "waiting" or "generating" reservations. No separate queue data structure. Worker processes oldest waiting reservation (by created_at) every 2 seconds.

**Race Condition Handling**: `TryStartProcessing` atomically transitions "waiting" → "generating" to prevent multiple workers from handling the same reservation (uses SQL WHERE clause: `WHERE uuid = ? AND status = 'waiting'`).

**Background Worker**: Dedicated goroutine polls database every 2 seconds, cancels stale reservations, and processes oldest waiting reservation sequentially (one at a time).

**Stale Cancellation**: Worker automatically updates waiting reservations to 'canceled' status if not polled for 1+ minute (via last_get_at or created_at timestamps).

**Worker Lifecycle**: Worker starts with main server, respects context cancellation for graceful shutdown. Server handles SIGINT/SIGTERM signals.

**Ollama Integration**: Client interface (`internal/ollama/client.go`) with factory pattern providing Real, Mock, and Test implementations. Factory selects between Real and Mock based on `OLLAMA_MOCK` environment variable. TestClient must be instantiated manually in unit tests.

**Transaction Management**: Repository provides `BeginTx` for transactional operations. Processor uses transactions when updating reservation status to ensure atomicity.

### Directory Structure

```
internal/
├── database/           # Repository pattern for data access
│   ├── repository.go          # Interface definitions
│   └── sqlite_repository.go   # SQLite implementation
├── handlers/           # HTTP request handlers (business logic)
│   ├── get_reservation.go     # GET /api/reservation/:uuid
│   └── post_reservation.go    # POST /api/reservation
├── worker/            # Background worker for processing queue
│   └── worker.go             # Worker implementation (2-second polling)
├── ollama/            # Ollama client abstraction
│   ├── client.go             # Client interface
│   ├── factory.go            # Factory for selecting implementation
│   ├── real_client.go        # Production client (calls Ollama API)
│   ├── mock_client.go        # Mock for testing
│   └── test_client.go        # Test implementation
├── processor/         # Ollama processing logic
│   └── processor.go          # Ollama request and DB update
└── errors/            # Custom error types
    └── http_error.go         # HTTP error wrapper

db/
├── migrations/        # SQL migration files
├── dev/              # Development SQLite database
├── test/             # Test SQLite database
└── stg/              # Staging SQLite database

templates/            # Ollama prompt templates (JSON)
```

## Database Schema

**reservations** table tracks the complete lifecycle of each fortune reservation:
- `uuid`: UUIDv4 identifier returned to client
- `user_input`: User's question or request (required, max 64 characters)
- `status`: One of "waiting", "generating", "completed", "canceled", "error"
- `fortune`, `message`, `face`: LLM-generated content (NULL until completed)
- `error_message`: Set when status is "error"
- `created_at`, `updated_at`, `completed_at`: Timestamps
- `last_get_at`: Last time this reservation was accessed via GET (NULL if never accessed)
- `client_ip`: Client IP address for rate limiting (NULL for legacy records)

**User Input Integration**: The processor appends the user's `user_input` as a user role message to the template messages before sending to Ollama. This allows users to customize their fortune with specific questions like "今年の恋愛運について教えてください".

**Stale Reservation Cleanup**: Background worker automatically sets status='canceled' for waiting reservations not polled for 1+ minute. Prevents abandoned reservations from clogging the queue. Reservations are considered stale if:
- `last_get_at` exists and is older than 60 seconds, OR
- `last_get_at` is NULL (never polled) and `created_at` is older than 60 seconds

Status transitions:
- waiting → generating → (completed | error)
- waiting → canceled (automatic, after 1 minute without polling)

## Important Implementation Details

**Ollama Template Format**: Templates in `templates/` are JSON arrays of messages with `role` and `content`. Example:
```json
[
  {"role": "system", "content": "You are a fortune teller..."},
  {"role": "user", "content": "Generate a fortune"}
]
```

**Ollama Response Parsing**: Processor expects Ollama to return JSON with `fortune`, `message`, and `advice` fields. Parse errors result in "error" status.

**Model Selection**: Processor uses model "gpt-oss:20b". Update `processor/processor.go:70` to change model.

**Database Path**: Server selects database path based on `ENVIRONMENT` variable:
- `development`: `db/dev/omikuji.db` (default if unset)
- `test`: `db/test/omikuji.db`
- `staging`: `db/stg/omikuji.db`
- `production`: `omikuji.db` (working directory)

## Server Port Configuration

Server port is determined by environment variables and deployment context:

**Port Configuration Priority:**
1. If `PORT` environment variable is set, use that value directly
2. Otherwise, determine port based on `ENVIRONMENT` variable:
   - `development`: 8000 (default if ENVIRONMENT unset)
   - `test`: 8001
   - `staging`: 8080
   - `production`: 8080

**Usage Examples:**
```bash
# Use environment-based default (ENVIRONMENT=development → port 8000)
go run .

# Override with explicit PORT for any environment
PORT=9000 go run .

# Set specific environment with its default port
ENVIRONMENT=staging go run .  # → port 8080

# Override environment-default port
ENVIRONMENT=development PORT=3000 go run .  # → port 3000
```

**Why different default ports by environment:**
- Development (8000): Standard non-privileged development port
- Testing (8001): Avoids conflict with development server running in parallel
- Staging/Production (8080): Standard HTTP proxy port

## Working with Ollama

The Ollama client factory (`internal/ollama/factory.go`) selects implementation based on `OLLAMA_MOCK` environment variable:
- `OLLAMA_MOCK=true`: MockClient - Returns hardcoded Japanese response "これはモックレスポンスです。実際のOllamaとは疎通していません。" with 4-second delay
- `OLLAMA_MOCK` unset or other value: RealClient - Makes actual HTTP requests to Ollama API
- `OLLAMA_URL` environment variable: Configures Ollama API endpoint (default: `http://localhost:11434`)

**TestClient**: Not selected by factory. Must be instantiated directly in unit tests using `NewTestClient()`, `NewTestClientWithResponse()`, or `NewTestClientWithError()`.

**Usage examples**:
```bash
# Use mock client (no Ollama service required)
OLLAMA_MOCK=true go run .

# Use real client with default URL
go run .

# Use real client with custom Ollama URL
OLLAMA_URL=http://custom-server:11434 go run .
```

When adding Ollama-dependent features, use the `ollama.Client` interface to maintain testability.

## Database Migration Workflow

Migrations are manual SQL files in `db/migrations/`. To add a new migration:
1. Create `db/migrations/00X_description.sql`
2. Run against each environment database manually
3. Update this documentation if schema changes affect application logic

**Recent Migrations:**
- `002_add_user_input_to_reservations.sql`: Adds `user_input` column (required, max 64 chars) for personalized fortune generation
- `003_add_last_get_at_to_reservations.sql`: Adds `last_get_at` timestamp tracking and composite index for automatic stale reservation cleanup
- `005_add_client_ip_to_reservations.sql`: Adds `client_ip` column for IP-based rate limiting

## Error Handling

Use `internal/errors.HTTPError` for handler errors. Provides `StatusCode` and `Message` fields. Example:
```go
return nil, apperrors.NotFound("Reservation not found")
return nil, apperrors.InternalServerError("Database error", err)
```

Main handlers check for `*apperrors.HTTPError` type and extract status code.

## Rate Limiting

**IP-based Request Limit**: Each client IP can have at most 2 pending reservations (status "waiting" or "generating") at any time. If a client attempts to create a third reservation while two are still pending, the request is rejected with HTTP 429.

**IP Extraction**: Client IP is extracted from the `X-Forwarded-For` header (for proxy/load balancer support), falling back to `RemoteAddr` if the header is absent. IPs are normalized using `net.ParseIP`.

**Failure Behavior**: If IP extraction fails (empty string), rate limiting is skipped and the reservation is allowed. This ensures service availability even in edge cases.

**Legacy Records**: Existing reservations created before the IP tracking feature have `client_ip = NULL` and are not counted toward any IP's limit.

## API Endpoints Reference

- `POST /api/reservation`: Create new reservation, returns `{"uuid": "..."}`
- `GET /api/reservation/:uuid`: Check status, may trigger processing if queue position is 0
- `GET /api/omikuji`: Legacy random fortune endpoint (not part of reservation system)
- `GET /health`: Health check

Full API specification in `docs/api-specification.md`.

## Code Style and Implementation Guidelines

### Comment Policy

Avoid over-commenting. Self-explanatory code does not need comments as they reduce readability.

Focus on "Why" and "Why not" in comments:
- Good: Explain reasoning behind non-obvious decisions
- Good: Document why an alternative approach was NOT chosen
- Bad: Describe what the code does (if it's already clear from the code itself)

Example:
```go
// Good: Explains "why"
// Use background context to survive HTTP request completion
bgCtx := context.Background()

// Bad: States the obvious
// Create a new context
bgCtx := context.Background()
```

### Git Commit Guidelines

**Commit Title Prefixes**: Always use prefixes to categorize changes:
- `feat:` New features
- `fix:` Bug fixes
- `refactor:` Code restructuring without behavior change
- `docs:` Documentation updates
- `test:` Test additions or modifications
- `chore:` Maintenance tasks (dependencies, build config, etc.)

Example: `feat: add queue position calculation for waiting reservations`

**Commit Size**: Keep commits around 50 lines or less. However, prioritize semantic coherence over line count. If a logical unit of work exceeds 50 lines, keep it together rather than splitting it artificially.

### Test Writing Guidelines

**Test Function Names**: Use necessary and sufficient names that clearly describe what is being tested.

Good examples:
```go
func TestGetReservation_WaitingStatus_ReturnsQueuePosition(t *testing.T)
func TestProcessReservation_OllamaFailure_SetsErrorStatus(t *testing.T)
```

**Test Documentation**: Document test considerations in multi-line Japanese comments at the beginning of each test:
```go
/*
検証項目:
- ステータスが "waiting" の予約を取得した場合
- キュー位置が正しく計算されること
- レスポンスにqueue_positionフィールドが含まれること
*/
func TestGetReservation_WaitingStatus_ReturnsQueuePosition(t *testing.T) {
    // Test implementation
}
```

**Test Structure**: Clearly separate Arrange/Act/Assert phases with blank lines:
```go
func TestExample(t *testing.T) {
    /*
    検証項目:
    - 項目1
    - 項目2
    */

    // Arrange
    repo := setupTestRepository()
    uuid := "test-uuid-123"

    // Act
    result, err := GetReservation(ctx, client, repo, &GetReservationRequest{UUID: uuid})

    // Assert
    if err != nil {
        t.Errorf("unexpected error: %v", err)
    }
    if result.Status != "waiting" {
        t.Errorf("expected status waiting, got %s", result.Status)
    }
}
```
