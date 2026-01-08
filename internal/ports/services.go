package ports

import (
	"context"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
)

// SERVICE PORTS (PRIMARY PORTS)
// ==============================
// These are PRIMARY PORTS in hexagonal architecture - they define the USE CASES
// of our application. External actors (like HTTP handlers, gRPC servers, CLI)
// interact with our business logic through these interfaces.
//
// This is where INVERSION OF CONTROL shines:
// - HTTP handlers don't call the service directly, they depend on this interface
// - The concrete service implementation is injected via Uber Dig
// - We can easily swap implementations or add new adapters (REST, gRPC, CLI)

// BookingService defines the business operations for ticket booking
// This interface represents the APPLICATION LAYER in hexagonal architecture
// It orchestrates the domain entities and repositories to fulfill use cases
type BookingService interface {
	// CreateBooking creates a new booking for the specified seats
	// This is a complex operation that involves:
	// 1. Validating the showtime exists
	// 2. Checking seat availability
	// 3. Creating the booking
	// 4. Marking seats as booked
	// All these steps should be atomic (all succeed or all fail)
	CreateBooking(ctx context.Context, userID, showtimeID string, seatIDs []string) (*domain.Booking, error)

	// GetBooking retrieves a booking by ID
	GetBooking(ctx context.Context, bookingID string) (*domain.Booking, error)

	// GetUserBookings retrieves all bookings for a user
	GetUserBookings(ctx context.Context, userID string) ([]*domain.Booking, error)

	// CancelBooking cancels an existing booking
	// This should:
	// 1. Validate the booking can be cancelled
	// 2. Update booking status
	// 3. Release the booked seats
	CancelBooking(ctx context.Context, bookingID string) error

	// ConfirmBooking confirms a pending booking (after payment)
	ConfirmBooking(ctx context.Context, bookingID string) error
}

// MovieService defines the business operations for movies
// In a real application, this might include additional logic like:
// - Validating movie data
// - Checking for duplicate movies
// - Handling movie ratings/reviews
type MovieService interface {
	// CreateMovie adds a new movie to the system
	CreateMovie(ctx context.Context, movie *domain.Movie) error

	// GetMovie retrieves a movie by ID
	GetMovie(ctx context.Context, movieID string) (*domain.Movie, error)

	// ListMovies retrieves all movies
	ListMovies(ctx context.Context) ([]*domain.Movie, error)

	// UpdateMovie updates an existing movie
	UpdateMovie(ctx context.Context, movie *domain.Movie) error

	// DeleteMovie removes a movie
	DeleteMovie(ctx context.Context, movieID string) error
}

// ShowtimeService defines the business operations for showtimes
type ShowtimeService interface {
	// CreateShowtime creates a new showtime and initializes its seats
	// This is a complex operation that should:
	// 1. Validate the movie exists
	// 2. Create the showtime
	// 3. Generate seats for the showtime
	CreateShowtime(ctx context.Context, showtime *domain.Showtime) error

	// GetShowtime retrieves a showtime by ID
	GetShowtime(ctx context.Context, showtimeID string) (*domain.Showtime, error)

	// GetMovieShowtimes retrieves all showtimes for a specific movie
	GetMovieShowtimes(ctx context.Context, movieID string) ([]*domain.Showtime, error)

	// GetAvailableSeats retrieves available seats for a showtime
	GetAvailableSeats(ctx context.Context, showtimeID string) ([]*domain.Seat, error)

	// ListShowtimes retrieves all showtimes
	ListShowtimes(ctx context.Context) ([]*domain.Showtime, error)
}

// WHY SEPARATE SERVICE INTERFACES?
// =================================
// 1. SINGLE RESPONSIBILITY: Each service handles one area of business logic
// 2. INTERFACE SEGREGATION: Clients only depend on methods they actually use
// 3. EASIER TESTING: Smaller interfaces are easier to mock
// 4. BETTER ORGANIZATION: Clear separation of concerns
//
// TEMPLATE FOR YOUR PRACTICE:
// You could create additional services like:
// - UserService: Handle user registration, authentication, profile
// - PaymentService: Process payments for bookings
// - NotificationService: Send booking confirmations, reminders
