package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// PRIMARY ADAPTER (HTTP Handler)
// ===============================
// This is a PRIMARY ADAPTER in hexagonal architecture
// It adapts HTTP requests to our business logic (service layer)
//
// Key characteristics:
// 1. Depends on ports.BookingService interface (not concrete implementation)
// 2. Handles HTTP-specific concerns (request parsing, response formatting, status codes)
// 3. Translates between HTTP world and domain world
// 4. Uses DEPENDENCY INJECTION - service is provided via constructor

// BookingHandler handles HTTP requests for booking operations
type BookingHandler struct {
	bookingService ports.BookingService
}

// NewBookingHandler creates a new booking handler
// Notice DEPENDENCY INJECTION: the service is passed in, not created inside
// Uber Dig will provide the implementation at runtime
func NewBookingHandler(bookingService ports.BookingService) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
	}
}

// CreateBookingRequest represents the HTTP request body for creating a booking
type CreateBookingRequest struct {
	UserID     string   `json:"user_id" binding:"required"`
	ShowtimeID string   `json:"showtime_id" binding:"required"`
	SeatIDs    []string `json:"seat_ids" binding:"required,min=1"`
}

// CreateBooking handles POST /bookings
// This demonstrates how adapters translate between HTTP and domain
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	var req CreateBookingRequest

	// Parse and validate HTTP request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call business logic (through the port interface)
	// Notice we don't know or care about the actual implementation
	booking, err := h.bookingService.CreateBooking(c.Request.Context(), req.UserID, req.ShowtimeID, req.SeatIDs)
	if err != nil {
		// Translate domain errors to HTTP status codes
		// This is an adapter responsibility - keeping HTTP concerns out of business logic
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	// Return HTTP response
	c.JSON(http.StatusCreated, booking)
}

// GetBooking handles GET /bookings/:id
func (h *BookingHandler) GetBooking(c *gin.Context) {
	bookingID := c.Param("id")

	booking, err := h.bookingService.GetBooking(c.Request.Context(), bookingID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking)
}

// GetUserBookings handles GET /users/:userId/bookings
func (h *BookingHandler) GetUserBookings(c *gin.Context) {
	userID := c.Param("userId")

	bookings, err := h.bookingService.GetUserBookings(c.Request.Context(), userID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bookings": bookings})
}

// CancelBooking handles DELETE /bookings/:id
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	bookingID := c.Param("id")

	err := h.bookingService.CancelBooking(c.Request.Context(), bookingID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "booking cancelled successfully"})
}

// ConfirmBooking handles POST /bookings/:id/confirm
func (h *BookingHandler) ConfirmBooking(c *gin.Context) {
	bookingID := c.Param("id")

	err := h.bookingService.ConfirmBooking(c.Request.Context(), bookingID)
	if err != nil {
		statusCode := translateErrorToHTTPStatus(err)
		c.JSON(statusCode, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "booking confirmed successfully"})
}

// translateErrorToHTTPStatus maps domain errors to HTTP status codes
// This keeps HTTP concerns out of the business logic layer
// This is a key responsibility of the adapter layer
func translateErrorToHTTPStatus(err error) int {
	if domain.IsNotFoundError(err) {
		return http.StatusNotFound
	}

	if domain.IsBusinessRuleError(err) {
		return http.StatusBadRequest
	}

	// Default to internal server error for unexpected errors
	return http.StatusInternalServerError
}

// KEY TAKEAWAYS:
// ==============
// 1. Handler depends on SERVICE INTERFACE (ports.BookingService), not concrete implementation
// 2. Service is INJECTED via constructor (Dependency Injection)
// 3. Handler translates between HTTP and domain:
//    - Parses HTTP requests → domain method calls
//    - Domain results → HTTP responses
//    - Domain errors → HTTP status codes
// 4. All HTTP-specific code stays in this adapter layer
// 5. Business logic remains completely independent of HTTP/Gin
