package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// ShowtimeHandler handles HTTP requests for showtime operations
type ShowtimeHandler struct {
	showtimeService ports.ShowtimeService
}

// NewShowtimeHandler creates a new showtime handler
func NewShowtimeHandler(showtimeService ports.ShowtimeService) *ShowtimeHandler {
	return &ShowtimeHandler{
		showtimeService: showtimeService,
	}
}

// CreateShowtimeRequest represents the HTTP request for creating a showtime
type CreateShowtimeRequest struct {
	MovieID    string    `json:"movie_id" binding:"required"`
	Screen     string    `json:"screen" binding:"required"`
	StartTime  time.Time `json:"start_time" binding:"required"`
	EndTime    time.Time `json:"end_time" binding:"required"`
	Price      float64   `json:"price" binding:"required,min=0"`
	TotalSeats int       `json:"total_seats" binding:"required,min=1"`
}

// CreateShowtime handles POST /showtimes
func (h *ShowtimeHandler) CreateShowtime(c *gin.Context) {
	var req CreateShowtimeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	showtime := &domain.Showtime{
		MovieID:    req.MovieID,
		Screen:     req.Screen,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Price:      req.Price,
		TotalSeats: req.TotalSeats,
	}

	if err := h.showtimeService.CreateShowtime(c.Request.Context(), showtime); err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, showtime)
}

// GetShowtime handles GET /showtimes/:id
func (h *ShowtimeHandler) GetShowtime(c *gin.Context) {
	showtimeID := c.Param("id")

	showtime, err := h.showtimeService.GetShowtime(c.Request.Context(), showtimeID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, showtime)
}

// GetMovieShowtimes handles GET /movies/:movieId/showtimes
func (h *ShowtimeHandler) GetMovieShowtimes(c *gin.Context) {
	movieID := c.Param("movieId")

	showtimes, err := h.showtimeService.GetMovieShowtimes(c.Request.Context(), movieID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"showtimes": showtimes})
}

// GetAvailableSeats handles GET /showtimes/:id/seats/available
func (h *ShowtimeHandler) GetAvailableSeats(c *gin.Context) {
	showtimeID := c.Param("id")

	seats, err := h.showtimeService.GetAvailableSeats(c.Request.Context(), showtimeID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"seats": seats})
}

// ListShowtimes handles GET /showtimes
func (h *ShowtimeHandler) ListShowtimes(c *gin.Context) {
	showtimes, err := h.showtimeService.ListShowtimes(c.Request.Context())
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"showtimes": showtimes})
}

// PRACTICE TEMPLATE:
// ==================
// Implement these handlers yourself for practice:
//
// GetShowtimeSeats handles GET /showtimes/:id/seats
// - Returns ALL seats (both booked and available) for a showtime
// - Useful for displaying a seat map with booking status
// - You'll need to add a method to the showtime service
//
// GetShowtimesByDate handles GET /showtimes/date/:date
// - Get all showtimes for a specific date
// - Parse date from path parameter
// - Filter showtimes by date range (start of day to end of day)
// - Requires adding a new repository method and service method
