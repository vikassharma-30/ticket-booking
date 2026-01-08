package memory

import (
	"context"
	"sync"

	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// ADAPTERS IN HEXAGONAL ARCHITECTURE
// ===================================
// Adapters are the concrete implementations of ports (interfaces).
// This is a SECONDARY ADAPTER - it implements a driven/outbound port (repository).
//
// Key characteristics:
// 1. Implements the ports.MovieRepository interface
// 2. Contains infrastructure-specific code (in-memory storage)
// 3. Can be easily swapped with another adapter (PostgreSQL, MongoDB, etc.)
// 4. The core business logic doesn't know or care about this implementation

// movieRepository is an in-memory implementation of ports.MovieRepository
// In a real application, this would be replaced with a database implementation
type movieRepository struct {
	mu     sync.RWMutex           // Protects concurrent access to the map
	movies map[string]*domain.Movie // In-memory storage
}

// NewMovieRepository creates a new in-memory movie repository
// This function will be registered with Uber Dig to provide the MovieRepository dependency
func NewMovieRepository() ports.MovieRepository {
	return &movieRepository{
		movies: make(map[string]*domain.Movie),
	}
}

// Create adds a new movie to the in-memory store
func (r *movieRepository) Create(ctx context.Context, movie *domain.Movie) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Store a copy to prevent external modifications
	movieCopy := *movie
	r.movies[movie.ID] = &movieCopy

	return nil
}

// GetByID retrieves a movie by ID
func (r *movieRepository) GetByID(ctx context.Context, id string) (*domain.Movie, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	movie, exists := r.movies[id]
	if !exists {
		return nil, domain.ErrMovieNotFound
	}

	// Return a copy to prevent external modifications
	movieCopy := *movie
	return &movieCopy, nil
}

// GetAll retrieves all movies
func (r *movieRepository) GetAll(ctx context.Context) ([]*domain.Movie, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	movies := make([]*domain.Movie, 0, len(r.movies))
	for _, movie := range r.movies {
		// Return copies to prevent external modifications
		movieCopy := *movie
		movies = append(movies, &movieCopy)
	}

	return movies, nil
}

// Update updates an existing movie
func (r *movieRepository) Update(ctx context.Context, movie *domain.Movie) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.movies[movie.ID]; !exists {
		return domain.ErrMovieNotFound
	}

	// Store a copy to prevent external modifications
	movieCopy := *movie
	r.movies[movie.ID] = &movieCopy

	return nil
}

// Delete removes a movie from the store
func (r *movieRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.movies[id]; !exists {
		return domain.ErrMovieNotFound
	}

	delete(r.movies, id)
	return nil
}

// WHY IN-MEMORY FIRST?
// ====================
// Starting with in-memory implementation is great for:
// 1. Learning architecture patterns without database complexity
// 2. Fast development and testing
// 3. Easy to understand and debug
// 4. Later, you can add a PostgreSQL adapter without changing ANY business logic!
//
// CONCURRENCY SAFETY:
// ===================
// Notice the sync.RWMutex:
// - Multiple goroutines can read simultaneously (RLock)
// - Only one goroutine can write at a time (Lock)
// - This is important for web servers handling concurrent requests
