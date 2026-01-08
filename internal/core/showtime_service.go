package core

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// showtimeService implements the ports.ShowtimeService interface
// This service demonstrates coordination between multiple repositories
type showtimeService struct {
	showtimeRepo ports.ShowtimeRepository
	movieRepo    ports.MovieRepository
	seatRepo     ports.SeatRepository
}

// NewShowtimeService creates a new showtime service
// Notice it depends on THREE different repositories
// All are injected as interfaces (DEPENDENCY INVERSION)
func NewShowtimeService(
	showtimeRepo ports.ShowtimeRepository,
	movieRepo ports.MovieRepository,
	seatRepo ports.SeatRepository,
) ports.ShowtimeService {
	return &showtimeService{
		showtimeRepo: showtimeRepo,
		movieRepo:    movieRepo,
		seatRepo:     seatRepo,
	}
}

// CreateShowtime creates a new showtime and initializes its seats
// This demonstrates a complex use case involving multiple entities
func (s *showtimeService) CreateShowtime(ctx context.Context, showtime *domain.Showtime) error {
	// Business validation: verify movie exists
	if _, err := s.movieRepo.GetByID(ctx, showtime.MovieID); err != nil {
		return fmt.Errorf("movie not found: %w", err)
	}

	// Business validation: showtime should be in the future
	if showtime.StartTime.Before(time.Now()) {
		return domain.ErrInvalidShowtime
	}

	// Generate ID and timestamps
	showtime.ID = uuid.New().String()
	showtime.CreatedAt = time.Now()

	// Create the showtime
	if err := s.showtimeRepo.Create(ctx, showtime); err != nil {
		return fmt.Errorf("failed to create showtime: %w", err)
	}

	// Initialize seats for this showtime
	// This demonstrates how services can coordinate multiple operations
	if err := s.initializeSeats(ctx, showtime); err != nil {
		// If seat creation fails, we should ideally rollback the showtime
		// In a real system, you'd use database transactions
		_ = s.showtimeRepo.Delete(ctx, showtime.ID)
		return fmt.Errorf("failed to initialize seats: %w", err)
	}

	return nil
}

// initializeSeats creates seats for a showtime
// This is a helper method that encapsulates seat generation logic
// In a real system, seat layout might be more complex (rows, columns, sections)
func (s *showtimeService) initializeSeats(ctx context.Context, showtime *domain.Showtime) error {
	// Generate seats: A1-A10, B1-B10, etc.
	// This is simplified - real theaters have complex layouts
	rows := []string{"A", "B", "C", "D", "E"}
	seatsPerRow := showtime.TotalSeats / len(rows)

	for _, row := range rows {
		for i := 1; i <= seatsPerRow; i++ {
			seat := &domain.Seat{
				ID:         uuid.New().String(),
				ShowtimeID: showtime.ID,
				SeatNumber: fmt.Sprintf("%s%d", row, i),
				IsBooked:   false,
			}

			if err := s.seatRepo.Create(ctx, seat); err != nil {
				return fmt.Errorf("failed to create seat %s: %w", seat.SeatNumber, err)
			}
		}
	}

	return nil
}

// GetShowtime retrieves a showtime by ID
func (s *showtimeService) GetShowtime(ctx context.Context, showtimeID string) (*domain.Showtime, error) {
	showtime, err := s.showtimeRepo.GetByID(ctx, showtimeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get showtime: %w", err)
	}
	return showtime, nil
}

// GetMovieShowtimes retrieves all showtimes for a movie
func (s *showtimeService) GetMovieShowtimes(ctx context.Context, movieID string) ([]*domain.Showtime, error) {
	// Verify movie exists
	if _, err := s.movieRepo.GetByID(ctx, movieID); err != nil {
		return nil, fmt.Errorf("movie not found: %w", err)
	}

	showtimes, err := s.showtimeRepo.GetByMovieID(ctx, movieID)
	if err != nil {
		return nil, fmt.Errorf("failed to get movie showtimes: %w", err)
	}
	return showtimes, nil
}

// GetAvailableSeats retrieves available seats for a showtime
func (s *showtimeService) GetAvailableSeats(ctx context.Context, showtimeID string) ([]*domain.Seat, error) {
	// Verify showtime exists
	if _, err := s.showtimeRepo.GetByID(ctx, showtimeID); err != nil {
		return nil, fmt.Errorf("showtime not found: %w", err)
	}

	seats, err := s.seatRepo.GetAvailableSeats(ctx, showtimeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get available seats: %w", err)
	}
	return seats, nil
}

// ListShowtimes retrieves all showtimes
func (s *showtimeService) ListShowtimes(ctx context.Context) ([]*domain.Showtime, error) {
	showtimes, err := s.showtimeRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list showtimes: %w", err)
	}
	return showtimes, nil
}

// PRACTICE TEMPLATE:
// ==================
// Try implementing these additional methods yourself:
//
// UpdateShowtime(ctx context.Context, showtime *domain.Showtime) error
// - Validate the showtime exists
// - Check if there are existing bookings (business rule: can't modify showtime with bookings)
// - Update the showtime
//
// DeleteShowtime(ctx context.Context, showtimeID string) error
// - Validate the showtime exists
// - Check if there are bookings (business rule: can't delete showtime with bookings)
// - Delete all seats for this showtime
// - Delete the showtime
//
// GetBookedSeatsCount(ctx context.Context, showtimeID string) (int, error)
// - Get all seats for the showtime
// - Count how many are booked
// - Return the count
