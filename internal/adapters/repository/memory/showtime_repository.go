package memory

import (
	"context"
	"sync"

	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// showtimeRepository implements ports.ShowtimeRepository using in-memory storage
type showtimeRepository struct {
	mu        sync.RWMutex
	showtimes map[string]*domain.Showtime
}

// NewShowtimeRepository creates a new in-memory showtime repository
func NewShowtimeRepository() ports.ShowtimeRepository {
	return &showtimeRepository{
		showtimes: make(map[string]*domain.Showtime),
	}
}

func (r *showtimeRepository) Create(ctx context.Context, showtime *domain.Showtime) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	showtimeCopy := *showtime
	r.showtimes[showtime.ID] = &showtimeCopy
	return nil
}

func (r *showtimeRepository) GetByID(ctx context.Context, id string) (*domain.Showtime, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	showtime, exists := r.showtimes[id]
	if !exists {
		return nil, domain.ErrShowtimeNotFound
	}

	showtimeCopy := *showtime
	return &showtimeCopy, nil
}

// GetByMovieID retrieves all showtimes for a specific movie
// This demonstrates filtering in-memory data
func (r *showtimeRepository) GetByMovieID(ctx context.Context, movieID string) ([]*domain.Showtime, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Showtime
	for _, showtime := range r.showtimes {
		if showtime.MovieID == movieID {
			showtimeCopy := *showtime
			result = append(result, &showtimeCopy)
		}
	}

	return result, nil
}

func (r *showtimeRepository) GetAll(ctx context.Context) ([]*domain.Showtime, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	showtimes := make([]*domain.Showtime, 0, len(r.showtimes))
	for _, showtime := range r.showtimes {
		showtimeCopy := *showtime
		showtimes = append(showtimes, &showtimeCopy)
	}

	return showtimes, nil
}

func (r *showtimeRepository) Update(ctx context.Context, showtime *domain.Showtime) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.showtimes[showtime.ID]; !exists {
		return domain.ErrShowtimeNotFound
	}

	showtimeCopy := *showtime
	r.showtimes[showtime.ID] = &showtimeCopy
	return nil
}

func (r *showtimeRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.showtimes[id]; !exists {
		return domain.ErrShowtimeNotFound
	}

	delete(r.showtimes, id)
	return nil
}
