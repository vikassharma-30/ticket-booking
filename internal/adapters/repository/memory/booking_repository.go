package memory

import (
	"context"
	"sync"

	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// bookingRepository implements ports.BookingRepository using in-memory storage
type bookingRepository struct {
	mu       sync.RWMutex
	bookings map[string]*domain.Booking
}

// NewBookingRepository creates a new in-memory booking repository
func NewBookingRepository() ports.BookingRepository {
	return &bookingRepository{
		bookings: make(map[string]*domain.Booking),
	}
}

func (r *bookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Deep copy the booking including the SeatIDs slice
	bookingCopy := *booking
	bookingCopy.SeatIDs = make([]string, len(booking.SeatIDs))
	copy(bookingCopy.SeatIDs, booking.SeatIDs)

	r.bookings[booking.ID] = &bookingCopy
	return nil
}

func (r *bookingRepository) GetByID(ctx context.Context, id string) (*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	booking, exists := r.bookings[id]
	if !exists {
		return nil, domain.ErrBookingNotFound
	}

	// Deep copy
	bookingCopy := *booking
	bookingCopy.SeatIDs = make([]string, len(booking.SeatIDs))
	copy(bookingCopy.SeatIDs, booking.SeatIDs)

	return &bookingCopy, nil
}

// GetByUserID retrieves all bookings for a specific user
func (r *bookingRepository) GetByUserID(ctx context.Context, userID string) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Booking
	for _, booking := range r.bookings {
		if booking.UserID == userID {
			bookingCopy := *booking
			bookingCopy.SeatIDs = make([]string, len(booking.SeatIDs))
			copy(bookingCopy.SeatIDs, booking.SeatIDs)
			result = append(result, &bookingCopy)
		}
	}

	return result, nil
}

// GetByShowtimeID retrieves all bookings for a specific showtime
func (r *bookingRepository) GetByShowtimeID(ctx context.Context, showtimeID string) ([]*domain.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Booking
	for _, booking := range r.bookings {
		if booking.ShowtimeID == showtimeID {
			bookingCopy := *booking
			bookingCopy.SeatIDs = make([]string, len(booking.SeatIDs))
			copy(bookingCopy.SeatIDs, booking.SeatIDs)
			result = append(result, &bookingCopy)
		}
	}

	return result, nil
}

func (r *bookingRepository) Update(ctx context.Context, booking *domain.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.bookings[booking.ID]; !exists {
		return domain.ErrBookingNotFound
	}

	// Deep copy
	bookingCopy := *booking
	bookingCopy.SeatIDs = make([]string, len(booking.SeatIDs))
	copy(bookingCopy.SeatIDs, booking.SeatIDs)

	r.bookings[booking.ID] = &bookingCopy
	return nil
}

func (r *bookingRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.bookings[id]; !exists {
		return domain.ErrBookingNotFound
	}

	delete(r.bookings, id)
	return nil
}

// PRACTICE TEMPLATE:
// ==================
// Try implementing additional query methods yourself:
//
// GetByStatus(ctx context.Context, status domain.BookingStatus) ([]*domain.Booking, error)
// - Filter bookings by their status
// - Useful for finding all pending or confirmed bookings
//
// GetByUserAndStatus(ctx context.Context, userID string, status domain.BookingStatus) ([]*domain.Booking, error)
// - Combine two filters: user ID and status
// - Example: Get all confirmed bookings for a user
//
// CountByShowtime(ctx context.Context, showtimeID string) (int, error)
// - Count how many bookings exist for a showtime
// - Useful for analytics
