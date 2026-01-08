package core

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// movieService implements the ports.MovieService interface
// This demonstrates a simpler service with straightforward CRUD operations
type movieService struct {
	movieRepo ports.MovieRepository
}

// NewMovieService creates a new movie service
// Again, notice DEPENDENCY INJECTION - the repository is passed in, not created inside
func NewMovieService(movieRepo ports.MovieRepository) ports.MovieService {
	return &movieService{
		movieRepo: movieRepo,
	}
}

// CreateMovie creates a new movie
// Notice how business logic (validation, ID generation, timestamps) lives here
func (s *movieService) CreateMovie(ctx context.Context, movie *domain.Movie) error {
	// Business validation
	if movie.Title == "" {
		return domain.ErrInvalidInput
	}

	// Generate ID and timestamps
	movie.ID = uuid.New().String()
	movie.CreatedAt = time.Now()
	movie.UpdatedAt = time.Now()

	// Delegate to repository (infrastructure concern)
	if err := s.movieRepo.Create(ctx, movie); err != nil {
		return fmt.Errorf("failed to create movie: %w", err)
	}

	return nil
}

// GetMovie retrieves a movie by ID
func (s *movieService) GetMovie(ctx context.Context, movieID string) (*domain.Movie, error) {
	movie, err := s.movieRepo.GetByID(ctx, movieID)
	if err != nil {
		return nil, fmt.Errorf("failed to get movie: %w", err)
	}
	return movie, nil
}

// ListMovies retrieves all movies
func (s *movieService) ListMovies(ctx context.Context) ([]*domain.Movie, error) {
	movies, err := s.movieRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list movies: %w", err)
	}
	return movies, nil
}

// UpdateMovie updates an existing movie
func (s *movieService) UpdateMovie(ctx context.Context, movie *domain.Movie) error {
	// Verify movie exists
	if _, err := s.movieRepo.GetByID(ctx, movie.ID); err != nil {
		return fmt.Errorf("movie not found: %w", err)
	}

	// Update timestamp
	movie.UpdatedAt = time.Now()

	if err := s.movieRepo.Update(ctx, movie); err != nil {
		return fmt.Errorf("failed to update movie: %w", err)
	}

	return nil
}

// DeleteMovie deletes a movie
// In a real system, you might want to check if there are active showtimes
// before allowing deletion (business rule)
func (s *movieService) DeleteMovie(ctx context.Context, movieID string) error {
	// Verify movie exists
	if _, err := s.movieRepo.GetByID(ctx, movieID); err != nil {
		return fmt.Errorf("movie not found: %w", err)
	}

	if err := s.movieRepo.Delete(ctx, movieID); err != nil {
		return fmt.Errorf("failed to delete movie: %w", err)
	}

	return nil
}
