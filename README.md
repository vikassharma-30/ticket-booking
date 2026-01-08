# Movie Ticket Booking System

A comprehensive example project demonstrating **Hexagonal Architecture**, **Dependency Injection with Uber Dig**, and **Inversion of Control** in Go.

## Architecture Overview

This project follows **Hexagonal Architecture** (also known as Ports and Adapters), which separates business logic from external concerns.

```
┌─────────────────────────────────────────────────────────┐
│                    ADAPTERS (External)                   │
│  ┌────────────────────┐      ┌─────────────────────┐   │
│  │  HTTP Handlers     │      │  In-Memory Repos    │   │
│  │  (Gin Framework)   │      │  (Storage)          │   │
│  │  [Primary/Driving] │      │  [Secondary/Driven] │   │
│  └─────────┬──────────┘      └──────────┬──────────┘   │
│            │                             │               │
│            │ implements                  │ implements    │
│            ↓                             ↓               │
├───────────────────────────────────────────────────────────┤
│                         PORTS                            │
│  ┌─────────────────────────────────────────────────┐   │
│  │        Service Interfaces (Primary Ports)        │   │
│  │  BookingService, MovieService, ShowtimeService  │   │
│  └─────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────┐   │
│  │      Repository Interfaces (Secondary Ports)     │   │
│  │  BookingRepo, MovieRepo, ShowtimeRepo, SeatRepo │   │
│  └─────────────────────────────────────────────────┘   │
├───────────────────────────────────────────────────────────┤
│                    CORE (Business Logic)                 │
│  ┌─────────────────────────────────────────────────┐   │
│  │              Domain Entities                     │   │
│  │     Movie, Showtime, Seat, Booking              │   │
│  └─────────────────────────────────────────────────┘   │
│  ┌─────────────────────────────────────────────────┐   │
│  │              Business Services                   │   │
│  │  bookingService, movieService, showtimeService  │   │
│  └─────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

## Project Structure

```
ticket-booking/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point, Dig container setup
├── internal/
│   ├── domain/                     # Core business entities
│   │   ├── movie.go               # Movie, Showtime, Seat entities
│   │   ├── booking.go             # Booking entity
│   │   └── errors.go              # Domain-specific errors
│   ├── ports/                      # Interfaces (Hexagonal Architecture ports)
│   │   ├── repositories.go        # Repository interfaces (secondary ports)
│   │   └── services.go            # Service interfaces (primary ports)
│   ├── core/                       # Business logic implementation
│   │   ├── booking_service.go     # Booking use cases
│   │   ├── movie_service.go       # Movie operations
│   │   └── showtime_service.go    # Showtime operations
│   └── adapters/                   # External world implementations
│       ├── repository/
│       │   └── memory/            # In-memory storage adapters
│       │       ├── movie_repository.go
│       │       ├── showtime_repository.go
│       │       ├── seat_repository.go
│       │       └── booking_repository.go
│       └── http/                  # HTTP adapters
│           ├── handlers/          # HTTP request handlers
│           │   ├── booking_handler.go
│           │   ├── movie_handler.go
│           │   └── showtime_handler.go
│           └── router.go          # Route configuration
├── go.mod
└── README.md
```

## Key Concepts Explained

### 1. Hexagonal Architecture (Ports & Adapters)

**Ports** are interfaces that define boundaries:
- **Primary Ports** (Driving): Define use cases (e.g., `BookingService` interface)
- **Secondary Ports** (Driven): Define external dependencies (e.g., `BookingRepository` interface)

**Adapters** are concrete implementations:
- **Primary Adapters**: HTTP handlers, CLI, gRPC servers
- **Secondary Adapters**: Database repositories, external APIs, message queues

**Benefits:**
- Business logic is independent of frameworks and databases
- Easy to test (mock interfaces)
- Easy to swap implementations (in-memory → PostgreSQL)

### 2. Dependency Injection with Uber Dig

Uber Dig is a reflection-based dependency injection container.

**How it works:**
```go
// 1. Create a container
container := dig.New()

// 2. Register providers (constructors)
container.Provide(memory.NewMovieRepository)  // Returns ports.MovieRepository
container.Provide(core.NewMovieService)        // Needs ports.MovieRepository

// 3. Invoke a function - Dig resolves dependencies automatically
container.Invoke(run)  // run() receives fully wired dependencies
```

**Key benefits:**
- Automatic dependency resolution
- Compile-time type safety
- Reduces boilerplate code
- Singleton lifecycle by default

### 3. Inversion of Control (IoC)

Instead of:
```go
// BAD: Service creates its dependencies (tight coupling)
func NewBookingService() *BookingService {
    repo := memory.NewBookingRepository()  // Hard-coded dependency
    return &BookingService{repo: repo}
}
```

We do:
```go
// GOOD: Dependencies are injected (loose coupling)
func NewBookingService(repo ports.BookingRepository) ports.BookingService {
    return &bookingService{repo: repo}
}
```

**Benefits:**
- Core depends on abstractions (interfaces), not concrete types
- Easy to swap implementations
- Better testability
- Follows Dependency Inversion Principle (SOLID)

## Running the Application

### Start the server

```bash
cd ticket-booking
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

### API Endpoints

#### Health Check
```bash
curl http://localhost:8080/health
```

#### Movies

**Create a movie:**
```bash
curl -X POST http://localhost:8080/api/v1/movies \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Inception",
    "description": "A thief who steals corporate secrets through dream-sharing technology",
    "duration": 148,
    "release_date": "2010-07-16T00:00:00Z",
    "genre": "Sci-Fi",
    "rating": 8.8
  }'
```

**List all movies:**
```bash
curl http://localhost:8080/api/v1/movies
```

**Get a specific movie:**
```bash
curl http://localhost:8080/api/v1/movies/{movie_id}
```

#### Showtimes

**Create a showtime:**
```bash
curl -X POST http://localhost:8080/api/v1/showtimes \
  -H "Content-Type: application/json" \
  -d '{
    "movie_id": "{movie_id}",
    "screen": "Screen 1",
    "start_time": "2026-01-10T18:00:00Z",
    "end_time": "2026-01-10T20:30:00Z",
    "price": 15.99,
    "total_seats": 50
  }'
```

**Get showtimes for a movie:**
```bash
curl http://localhost:8080/api/v1/movies/{movie_id}/showtimes
```

**Get available seats:**
```bash
curl http://localhost:8080/api/v1/showtimes/{showtime_id}/seats/available
```

#### Bookings

**Create a booking:**
```bash
curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "showtime_id": "{showtime_id}",
    "seat_ids": ["{seat_id_1}", "{seat_id_2}"]
  }'
```

**Get a booking:**
```bash
curl http://localhost:8080/api/v1/bookings/{booking_id}
```

**Confirm a booking (after payment):**
```bash
curl -X POST http://localhost:8080/api/v1/bookings/{booking_id}/confirm
```

**Cancel a booking:**
```bash
curl -X DELETE http://localhost:8080/api/v1/bookings/{booking_id}
```

**Get user bookings:**
```bash
curl http://localhost:8080/api/v1/users/user123/bookings
```

## Code Walkthrough

### 1. Domain Layer (Core)

The domain layer contains entities and business rules:

```go
// domain/booking.go
type Booking struct {
    ID         string
    UserID     string
    Status     BookingStatus
    // ...
}

// Business logic lives in the domain
func (b *Booking) Cancel() error {
    if !b.CanBeCancelled() {
        return ErrCannotCancelBooking
    }
    b.Status = BookingStatusCancelled
    return nil
}
```

### 2. Ports Layer (Interfaces)

Ports define contracts between layers:

```go
// ports/repositories.go
type BookingRepository interface {
    Create(ctx context.Context, booking *domain.Booking) error
    GetByID(ctx context.Context, id string) (*domain.Booking, error)
    // ...
}

// ports/services.go
type BookingService interface {
    CreateBooking(ctx context.Context, userID, showtimeID string, seatIDs []string) (*domain.Booking, error)
    // ...
}
```

### 3. Core Layer (Business Logic)

Services orchestrate domain entities and repositories:

```go
// core/booking_service.go
type bookingService struct {
    bookingRepo  ports.BookingRepository  // Depends on interface, not concrete type
    seatRepo     ports.SeatRepository
    showtimeRepo ports.ShowtimeRepository
}

func NewBookingService(
    bookingRepo ports.BookingRepository,
    seatRepo ports.SeatRepository,
    showtimeRepo ports.ShowtimeRepository,
) ports.BookingService {
    return &bookingService{
        bookingRepo:  bookingRepo,
        seatRepo:     seatRepo,
        showtimeRepo: showtimeRepo,
    }
}
```

### 4. Adapters Layer

**Repository Adapter (Secondary):**
```go
// adapters/repository/memory/booking_repository.go
type bookingRepository struct {
    mu       sync.RWMutex
    bookings map[string]*domain.Booking
}

func NewBookingRepository() ports.BookingRepository {
    return &bookingRepository{
        bookings: make(map[string]*domain.Booking),
    }
}
```

**HTTP Handler Adapter (Primary):**
```go
// adapters/http/handlers/booking_handler.go
type BookingHandler struct {
    bookingService ports.BookingService  // Depends on interface
}

func NewBookingHandler(bookingService ports.BookingService) *BookingHandler {
    return &BookingHandler{bookingService: bookingService}
}
```

### 5. Dependency Injection Setup

```go
// cmd/api/main.go
func buildContainer(container *dig.Container) error {
    // Register repositories
    container.Provide(memory.NewBookingRepository)

    // Register services (Dig injects repository dependencies automatically)
    container.Provide(core.NewBookingService)

    // Register handlers (Dig injects service dependencies automatically)
    container.Provide(handlers.NewBookingHandler)

    // Register router (Dig injects all handlers automatically)
    container.Provide(http.SetupRouter)

    return nil
}
```

## Practice Exercises

### Exercise 1: Add a New Repository Method
Add `GetByStatus` to `BookingRepository`:

1. Add method to interface in `ports/repositories.go`
2. Implement in `adapters/repository/memory/booking_repository.go`
3. Use it in `core/booking_service.go` to add a new service method
4. Expose via HTTP in `handlers/booking_handler.go`

### Exercise 2: Add User Authentication
Create a new `UserService`:

1. Define `User` entity in `domain/user.go`
2. Create `UserRepository` interface in `ports/repositories.go`
3. Create `UserService` interface in `ports/services.go`
4. Implement `userService` in `core/user_service.go`
5. Implement `userRepository` in `adapters/repository/memory/user_repository.go`
6. Create `UserHandler` in `adapters/http/handlers/user_handler.go`
7. Register everything in `cmd/api/main.go`

### Exercise 3: Add PostgreSQL Adapter
Replace in-memory storage with PostgreSQL:

1. Create `adapters/repository/postgres/` directory
2. Implement `PostgresBookingRepository` that implements `ports.BookingRepository`
3. In `cmd/api/main.go`, replace:
   ```go
   container.Provide(memory.NewBookingRepository)
   ```
   with:
   ```go
   container.Provide(postgres.NewBookingRepository)
   ```
4. No changes needed in business logic!

### Exercise 4: Add gRPC Adapter
Add gRPC support alongside HTTP:

1. Create `adapters/grpc/` directory
2. Define `.proto` files
3. Implement gRPC handlers using the same services
4. Register gRPC server in `main.go`
5. Both HTTP and gRPC share the same business logic!

## Testing Strategy

### Unit Testing Services

Mock the repository interfaces:

```go
// core/booking_service_test.go
type mockBookingRepo struct {
    mock.Mock
}

func (m *mockBookingRepo) Create(ctx context.Context, booking *domain.Booking) error {
    args := m.Called(ctx, booking)
    return args.Error(0)
}

func TestCreateBooking(t *testing.T) {
    mockRepo := new(mockBookingRepo)
    mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

    service := core.NewBookingService(mockRepo, ...)
    // Test the service
}
```

### Integration Testing Handlers

Use real services with in-memory repositories:

```go
// handlers/booking_handler_test.go
func TestBookingHandler(t *testing.T) {
    // Setup
    repo := memory.NewBookingRepository()
    service := core.NewBookingService(repo, ...)
    handler := handlers.NewBookingHandler(service)

    // Test HTTP requests
}
```

## Common Patterns

### Adding a New Feature

1. **Define domain entities** (`internal/domain/`)
2. **Define port interfaces** (`internal/ports/`)
3. **Implement business logic** (`internal/core/`)
4. **Implement adapters** (`internal/adapters/`)
5. **Register with Dig** (`cmd/api/main.go`)

### Swapping an Adapter

Want to switch from in-memory to PostgreSQL?

1. Implement `PostgresBookingRepository` that satisfies `ports.BookingRepository`
2. Change ONE line in `main.go`:
   ```go
   container.Provide(postgres.NewBookingRepository)
   ```
3. Done! No changes to business logic needed.

## Key Takeaways

1. **Hexagonal Architecture** separates business logic from external concerns
2. **Ports** are interfaces; **Adapters** are implementations
3. **Uber Dig** handles dependency injection automatically
4. **Inversion of Control** means dependencies are injected, not created
5. Business logic depends on **interfaces**, not concrete types
6. Easy to test, swap implementations, and add new features
7. Each layer can evolve independently

## Further Reading

- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
- [Uber Dig Documentation](https://pkg.go.dev/go.uber.org/dig)
- [SOLID Principles](https://en.wikipedia.org/wiki/SOLID)
- [Dependency Inversion Principle](https://en.wikipedia.org/wiki/Dependency_inversion_principle)

## Questions or Issues?

This is a learning project. Experiment, break things, and rebuild them!
