# Getting Started with Ticket Booking System

Welcome to your learning project for **Hexagonal Architecture**, **Uber Dig**, and **Inversion of Control** in Go!

## Quick Start

### 1. Run the Application

```bash
cd ticket-booking

# Option 1: Using the start script
./start.sh

# Option 2: Using go run directly
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

### 2. Test the Health Endpoint

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "ok",
  "service": "ticket-booking-api"
}
```

## Complete Example Workflow

Let's walk through a complete booking scenario:

### Step 1: Create a Movie

```bash
curl -X POST http://localhost:8080/api/v1/movies \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Matrix",
    "description": "A computer hacker learns about the true nature of reality",
    "duration": 136,
    "release_date": "1999-03-31T00:00:00Z",
    "genre": "Sci-Fi",
    "rating": 8.7
  }'
```

Response (save the movie ID):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "The Matrix",
  ...
}
```

### Step 2: Create a Showtime

```bash
curl -X POST http://localhost:8080/api/v1/showtimes \
  -H "Content-Type: application/json" \
  -d '{
    "movie_id": "550e8400-e29b-41d4-a716-446655440000",
    "screen": "Screen 1",
    "start_time": "2026-01-15T19:00:00Z",
    "end_time": "2026-01-15T21:30:00Z",
    "price": 12.50,
    "total_seats": 50
  }'
```

Response (save the showtime ID):
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "movie_id": "550e8400-e29b-41d4-a716-446655440000",
  ...
}
```

### Step 3: Check Available Seats

```bash
curl http://localhost:8080/api/v1/showtimes/660e8400-e29b-41d4-a716-446655440001/seats/available
```

Response:
```json
{
  "seats": [
    {
      "id": "seat-a1-id",
      "showtime_id": "660e8400-e29b-41d4-a716-446655440001",
      "seat_number": "A1",
      "is_booked": false
    },
    {
      "id": "seat-a2-id",
      "seat_number": "A2",
      ...
    },
    ...
  ]
}
```

### Step 4: Create a Booking

```bash
curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "showtime_id": "660e8400-e29b-41d4-a716-446655440001",
    "seat_ids": ["seat-a1-id", "seat-a2-id"]
  }'
```

Response:
```json
{
  "id": "booking-id",
  "user_id": "user123",
  "showtime_id": "660e8400-e29b-41d4-a716-446655440001",
  "seat_ids": ["seat-a1-id", "seat-a2-id"],
  "total_price": 25.00,
  "status": "pending",
  "booked_at": "2026-01-08T10:30:00Z"
}
```

### Step 5: Confirm the Booking (After Payment)

```bash
curl -X POST http://localhost:8080/api/v1/bookings/booking-id/confirm
```

Response:
```json
{
  "message": "booking confirmed successfully"
}
```

### Step 6: View User's Bookings

```bash
curl http://localhost:8080/api/v1/users/user123/bookings
```

### Step 7: Cancel a Booking (Optional)

```bash
curl -X DELETE http://localhost:8080/api/v1/bookings/booking-id
```

## Understanding the Architecture

### Dependency Flow

```
HTTP Request
    ↓
Gin Router (router.go)
    ↓
HTTP Handler (handlers/booking_handler.go)
    ↓ depends on
BookingService interface (ports/services.go)
    ↓ implemented by
bookingService (core/booking_service.go)
    ↓ depends on
BookingRepository interface (ports/repositories.go)
    ↓ implemented by
bookingRepository (adapters/repository/memory/booking_repository.go)
    ↓
In-Memory Storage
```

### How Uber Dig Wires Everything

When you start the application, this happens:

1. `main()` creates a Dig container
2. `buildContainer()` registers all constructors:
   ```go
   container.Provide(memory.NewBookingRepository)  // Returns ports.BookingRepository
   container.Provide(core.NewBookingService)        // Needs ports.BookingRepository
   container.Provide(handlers.NewBookingHandler)    // Needs ports.BookingService
   ```
3. Dig analyzes dependencies and creates a dependency graph
4. `container.Invoke(run)` starts the application
5. Dig creates instances in the correct order:
   - First: repositories (no dependencies)
   - Second: services (depend on repositories)
   - Third: handlers (depend on services)
   - Finally: router (depends on handlers)

### Why This Matters

**Traditional approach (tight coupling):**
```go
func main() {
    repo := memory.NewBookingRepository()
    service := core.NewBookingService(repo, ...) // Hard-coded dependency
    handler := handlers.NewBookingHandler(service)
    // If you want to change repo to PostgreSQL, you must change this file!
}
```

**With Dig (loose coupling):**
```go
func main() {
    container.Provide(postgres.NewBookingRepository) // Just change this line!
    container.Provide(core.NewBookingService)         // No changes needed
    container.Provide(handlers.NewBookingHandler)     // No changes needed
    // Business logic remains untouched!
}
```

## Code Exploration Guide

### Start Here (Recommended Reading Order)

1. **Domain Layer** - Core business logic
   - `internal/domain/movie.go` - Movie, Showtime, Seat entities
   - `internal/domain/booking.go` - Booking entity with business rules
   - `internal/domain/errors.go` - Domain-specific errors

2. **Ports Layer** - Interfaces (the contracts)
   - `internal/ports/repositories.go` - Data access interfaces
   - `internal/ports/services.go` - Business logic interfaces

3. **Core Layer** - Business logic implementation
   - `internal/core/booking_service.go` - Complex booking use cases
   - `internal/core/movie_service.go` - Simple CRUD operations
   - `internal/core/showtime_service.go` - Showtime with seat creation

4. **Adapters Layer** - External world
   - `internal/adapters/repository/memory/` - In-memory storage
   - `internal/adapters/http/handlers/` - HTTP request handling
   - `internal/adapters/http/router.go` - Route configuration

5. **Wiring** - Dependency injection
   - `cmd/api/main.go` - Application entry point with Dig setup

### Key Files with Lots of Comments

Every file contains detailed comments explaining:
- What the component does
- Why it's designed this way
- How it fits into the architecture
- Examples and hints

## Next Steps

### Practice Exercises

See `PRACTICE_GUIDE.md` for a complete step-by-step guide to implementing a User management feature. This will reinforce everything you've learned.

### Extend the System

Ideas for practice:
1. Add user authentication with JWT tokens
2. Add payment processing service
3. Add email notification service
4. Implement rate limiting middleware
5. Add request validation middleware
6. Swap in-memory storage with PostgreSQL
7. Add a gRPC adapter alongside HTTP
8. Implement caching layer
9. Add comprehensive logging
10. Write unit and integration tests

### Common Patterns to Practice

**Adding a new feature:**
1. Define domain entity (internal/domain/)
2. Add domain errors (internal/domain/errors.go)
3. Define repository interface (internal/ports/)
4. Define service interface (internal/ports/)
5. Implement service (internal/core/)
6. Implement repository (internal/adapters/repository/)
7. Implement HTTP handler (internal/adapters/http/handlers/)
8. Add routes (internal/adapters/http/router.go)
9. Register with Dig (cmd/api/main.go)

## Troubleshooting

### Build Errors

```bash
# Clean and rebuild
go clean
go build ./cmd/api/main.go
```

### Port Already in Use

```bash
# Change the port in cmd/api/main.go
return router.Run(":8081")  # Instead of :8080
```

### Cannot Find Module

```bash
# Download dependencies
go mod download
go mod tidy
```

## Resources

- **README.md** - Comprehensive architecture explanation
- **PRACTICE_GUIDE.md** - Step-by-step implementation guide
- Template files - Follow the TODOs to implement User feature
  - `internal/domain/user_template.go`
  - `internal/ports/user_ports_template.go`
  - `internal/core/user_service_template.go`
  - `internal/adapters/repository/memory/user_repository_template.go`
  - `internal/adapters/http/handlers/user_handler_template.go`

## Questions?

This is a learning project designed to help you understand:
- Hexagonal Architecture (Ports & Adapters)
- Dependency Injection with Uber Dig
- Inversion of Control principle
- Clean architecture patterns in Go

Experiment, break things, and learn! The detailed comments in every file will guide you.

Happy coding! 🚀
