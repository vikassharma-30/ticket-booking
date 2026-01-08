package ports

import (
	"context"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
)

// PORTS IN HEXAGONAL ARCHITECTURE
// ================================
// Ports are interfaces that define how the core business logic interacts with the outside world.
// There are two types of ports:
// 1. PRIMARY PORTS (Driving/Inbound): Used by external actors to interact with our app (e.g., HTTP handlers)
// 2. SECONDARY PORTS (Driven/Outbound): Used by our app to interact with external systems (e.g., databases)
//
// Repositories are SECONDARY PORTS - they define how our business logic accesses data
// The actual implementation (adapter) can be anything: in-memory, PostgreSQL, MongoDB, etc.
// This is the key to INVERSION OF CONTROL: our core business logic doesn't depend on
// concrete implementations, it depends on these interfaces.

// MovieRepository defines the interface for movie data access
// This is a port that will be implemented by an adapter (e.g., in-memory, PostgreSQL)
// The business logic depends on this interface, NOT on the concrete implementation
// This follows the Dependency Inversion Principle (the "D" in SOLID)
type MovieRepository interface {
	// Create adds a new movie to the repository
	Create(ctx context.Context, movie *domain.Movie) error

	// GetByID retrieves a movie by its ID
	// Returns domain.ErrMovieNotFound if movie doesn't exist
	GetByID(ctx context.Context, id string) (*domain.Movie, error)

	// GetAll retrieves all movies
	GetAll(ctx context.Context) ([]*domain.Movie, error)

	// Update updates an existing movie
	Update(ctx context.Context, movie *domain.Movie) error

	// Delete removes a movie from the repository
	Delete(ctx context.Context, id string) error
}

// ShowtimeRepository defines the interface for showtime data access
// Notice how each repository is focused on a single aggregate root
// This follows the Single Responsibility Principle
type ShowtimeRepository interface {
	// Create adds a new showtime
	Create(ctx context.Context, showtime *domain.Showtime) error

	// GetByID retrieves a showtime by its ID
	GetByID(ctx context.Context, id string) (*domain.Showtime, error)

	// GetByMovieID retrieves all showtimes for a specific movie
	GetByMovieID(ctx context.Context, movieID string) ([]*domain.Showtime, error)

	// GetAll retrieves all showtimes
	GetAll(ctx context.Context) ([]*domain.Showtime, error)

	// Update updates an existing showtime
	Update(ctx context.Context, showtime *domain.Showtime) error

	// Delete removes a showtime
	Delete(ctx context.Context, id string) error
}

// SeatRepository defines the interface for seat data access
type SeatRepository interface {
	// Create adds a new seat
	Create(ctx context.Context, seat *domain.Seat) error

	// GetByID retrieves a seat by its ID
	GetByID(ctx context.Context, id string) (*domain.Seat, error)

	// GetByShowtimeID retrieves all seats for a specific showtime
	GetByShowtimeID(ctx context.Context, showtimeID string) ([]*domain.Seat, error)

	// GetAvailableSeats retrieves all available (unbooked) seats for a showtime
	GetAvailableSeats(ctx context.Context, showtimeID string) ([]*domain.Seat, error)

	// Update updates a seat (typically used when booking/releasing a seat)
	Update(ctx context.Context, seat *domain.Seat) error

	// UpdateBatch updates multiple seats in a single operation
	// Useful for booking multiple seats atomically
	UpdateBatch(ctx context.Context, seats []*domain.Seat) error
}

// BookingRepository defines the interface for booking data access
type BookingRepository interface {
	// Create adds a new booking
	Create(ctx context.Context, booking *domain.Booking) error

	// GetByID retrieves a booking by its ID
	GetByID(ctx context.Context, id string) (*domain.Booking, error)

	// GetByUserID retrieves all bookings for a specific user
	GetByUserID(ctx context.Context, userID string) ([]*domain.Booking, error)

	// GetByShowtimeID retrieves all bookings for a specific showtime
	GetByShowtimeID(ctx context.Context, showtimeID string) ([]*domain.Booking, error)

	// Update updates an existing booking
	Update(ctx context.Context, booking *domain.Booking) error

	// Delete removes a booking
	Delete(ctx context.Context, id string) error
}

// WHY USE INTERFACES (PORTS)?
// ===========================
// 1. TESTABILITY: You can easily mock these interfaces for unit testing
// 2. FLEXIBILITY: You can swap implementations (in-memory → PostgreSQL) without changing business logic
// 3. DEPENDENCY INVERSION: Core business logic doesn't depend on external libraries/frameworks
// 4. ISOLATION: Each layer can evolve independently as long as the interface contract is maintained
//
// This is the essence of HEXAGONAL ARCHITECTURE and INVERSION OF CONTROL!
