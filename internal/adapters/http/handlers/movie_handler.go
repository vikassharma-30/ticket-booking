package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// MovieHandler handles HTTP requests for movie operations
type MovieHandler struct {
	movieService ports.MovieService
}

// NewMovieHandler creates a new movie handler
func NewMovieHandler(movieService ports.MovieService) *MovieHandler {
	return &MovieHandler{
		movieService: movieService,
	}
}

// CreateMovieRequest represents the HTTP request for creating a movie
type CreateMovieRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Duration    int       `json:"duration" binding:"required"`    // in minutes
	ReleaseDate time.Time `json:"release_date" binding:"required"`
	Genre       string    `json:"genre" binding:"required"`
	Rating      float64   `json:"rating" binding:"min=0,max=10"`
}

// CreateMovie handles POST /movies
func (h *MovieHandler) CreateMovie(c *gin.Context) {
	var req CreateMovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert HTTP request to domain entity
	movie := &domain.Movie{
		Title:       req.Title,
		Description: req.Description,
		Duration:    req.Duration,
		ReleaseDate: req.ReleaseDate,
		Genre:       req.Genre,
		Rating:      req.Rating,
	}

	// Call business logic through the port interface
	if err := h.movieService.CreateMovie(c.Request.Context(), movie); err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, movie)
}

// GetMovie handles GET /movies/:id
func (h *MovieHandler) GetMovie(c *gin.Context) {
	movieID := c.Param("id")

	movie, err := h.movieService.GetMovie(c.Request.Context(), movieID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, movie)
}

// ListMovies handles GET /movies
func (h *MovieHandler) ListMovies(c *gin.Context) {
	movies, err := h.movieService.ListMovies(c.Request.Context())
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"movies": movies})
}

// UpdateMovieRequest represents the HTTP request for updating a movie
type UpdateMovieRequest struct {
	ID          string    `json:"id" binding:"required"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Duration    int       `json:"duration"`
	ReleaseDate time.Time `json:"release_date"`
	Genre       string    `json:"genre"`
	Rating      float64   `json:"rating" binding:"min=0,max=10"`
}

// UpdateMovie handles PUT /movies/:id
func (h *MovieHandler) UpdateMovie(c *gin.Context) {
	movieID := c.Param("id")

	var req UpdateMovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ensure ID in path matches ID in body
	req.ID = movieID

	movie := &domain.Movie{
		ID:          req.ID,
		Title:       req.Title,
		Description: req.Description,
		Duration:    req.Duration,
		ReleaseDate: req.ReleaseDate,
		Genre:       req.Genre,
		Rating:      req.Rating,
	}

	if err := h.movieService.UpdateMovie(c.Request.Context(), movie); err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, movie)
}

// DeleteMovie handles DELETE /movies/:id
func (h *MovieHandler) DeleteMovie(c *gin.Context) {
	movieID := c.Param("id")

	if err := h.movieService.DeleteMovie(c.Request.Context(), movieID); err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "movie deleted successfully"})
}

// PRACTICE TEMPLATE:
// ==================
// Try adding these endpoints yourself:
//
// SearchMovies handles GET /movies/search?q=title&genre=action
// - Add query parameters to filter movies by title and/or genre
// - Parse query params using c.Query("q")
// - You'll need to add a SearchMovies method to the movie service
//
// GetMoviesByGenre handles GET /movies/genre/:genre
// - Get all movies of a specific genre
// - Similar to SearchMovies but cleaner REST API
