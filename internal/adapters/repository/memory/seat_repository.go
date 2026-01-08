package memory

import (
	"context"
	"sync"

	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// seatRepository implements ports.SeatRepository using in-memory storage
type seatRepository struct {
	mu    sync.RWMutex
	seats map[string]*domain.Seat
}

// NewSeatRepository creates a new in-memory seat repository
func NewSeatRepository() ports.SeatRepository {
	return &seatRepository{
		seats: make(map[string]*domain.Seat),
	}
}

func (r *seatRepository) Create(ctx context.Context, seat *domain.Seat) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	seatCopy := *seat
	r.seats[seat.ID] = &seatCopy
	return nil
}

func (r *seatRepository) GetByID(ctx context.Context, id string) (*domain.Seat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	seat, exists := r.seats[id]
	if !exists {
		return nil, domain.ErrSeatNotFound
	}

	seatCopy := *seat
	return &seatCopy, nil
}

// GetByShowtimeID retrieves all seats for a showtime
func (r *seatRepository) GetByShowtimeID(ctx context.Context, showtimeID string) ([]*domain.Seat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Seat
	for _, seat := range r.seats {
		if seat.ShowtimeID == showtimeID {
			seatCopy := *seat
			result = append(result, &seatCopy)
		}
	}

	return result, nil
}

// GetAvailableSeats retrieves only unbooked seats for a showtime
// This demonstrates filtering with business logic (IsAvailable)
func (r *seatRepository) GetAvailableSeats(ctx context.Context, showtimeID string) ([]*domain.Seat, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Seat
	for _, seat := range r.seats {
		if seat.ShowtimeID == showtimeID && seat.IsAvailable() {
			seatCopy := *seat
			result = append(result, &seatCopy)
		}
	}

	return result, nil
}

func (r *seatRepository) Update(ctx context.Context, seat *domain.Seat) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.seats[seat.ID]; !exists {
		return domain.ErrSeatNotFound
	}

	seatCopy := *seat
	r.seats[seat.ID] = &seatCopy
	return nil
}

// UpdateBatch updates multiple seats atomically
// In a real database, this would be a transaction
func (r *seatRepository) UpdateBatch(ctx context.Context, seats []*domain.Seat) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Verify all seats exist before updating any
	for _, seat := range seats {
		if _, exists := r.seats[seat.ID]; !exists {
			return domain.ErrSeatNotFound
		}
	}

	// Update all seats
	for _, seat := range seats {
		seatCopy := *seat
		r.seats[seat.ID] = &seatCopy
	}

	return nil
}
