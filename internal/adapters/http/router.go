package http

import (
	"github.com/gin-gonic/gin"
	"github.com/vikassharma-30/ticket-booking/internal/adapters/http/handlers"
)

// ROUTER SETUP
// ============
// The router wires HTTP routes to handlers
// Handlers are injected via dependency injection (Uber Dig provides them)

// RouterParams defines all the dependencies needed to set up routes
// This struct will be populated by Uber Dig
// Each handler is injected as a dependency
type RouterParams struct {
	MovieHandler    *handlers.MovieHandler
	ShowtimeHandler *handlers.ShowtimeHandler
	BookingHandler  *handlers.BookingHandler
}

// SetupRouter creates and configures the Gin router
// All handlers are injected via the RouterParams struct
// This is DEPENDENCY INJECTION in action!
func SetupRouter(params RouterParams) *gin.Engine {
	// Create Gin router with default middleware (logger, recovery)
	router := gin.Default()

	// API version 1 group
	v1 := router.Group("/api/v1")
	{
		// Movie routes
		movies := v1.Group("/movies")
		{
			movies.POST("", params.MovieHandler.CreateMovie)          // POST /api/v1/movies
			movies.GET("", params.MovieHandler.ListMovies)            // GET /api/v1/movies
			movies.GET("/:id", params.MovieHandler.GetMovie)          // GET /api/v1/movies/:id
			movies.PUT("/:id", params.MovieHandler.UpdateMovie)       // PUT /api/v1/movies/:id
			movies.DELETE("/:id", params.MovieHandler.DeleteMovie)    // DELETE /api/v1/movies/:id

			// Nested route: get showtimes for a specific movie
			movies.GET("/:movieId/showtimes", params.ShowtimeHandler.GetMovieShowtimes) // GET /api/v1/movies/:movieId/showtimes
		}

		// Showtime routes
		showtimes := v1.Group("/showtimes")
		{
			showtimes.POST("", params.ShowtimeHandler.CreateShowtime)      // POST /api/v1/showtimes
			showtimes.GET("", params.ShowtimeHandler.ListShowtimes)        // GET /api/v1/showtimes
			showtimes.GET("/:id", params.ShowtimeHandler.GetShowtime)      // GET /api/v1/showtimes/:id

			// Nested route: get available seats for a showtime
			showtimes.GET("/:id/seats/available", params.ShowtimeHandler.GetAvailableSeats) // GET /api/v1/showtimes/:id/seats/available
		}

		// Booking routes
		bookings := v1.Group("/bookings")
		{
			bookings.POST("", params.BookingHandler.CreateBooking)             // POST /api/v1/bookings
			bookings.GET("/:id", params.BookingHandler.GetBooking)             // GET /api/v1/bookings/:id
			bookings.DELETE("/:id", params.BookingHandler.CancelBooking)       // DELETE /api/v1/bookings/:id
			bookings.POST("/:id/confirm", params.BookingHandler.ConfirmBooking) // POST /api/v1/bookings/:id/confirm
		}

		// User routes (nested under users)
		users := v1.Group("/users")
		{
			users.GET("/:userId/bookings", params.BookingHandler.GetUserBookings) // GET /api/v1/users/:userId/bookings
		}
	}

	// Health check endpoint (outside API versioning)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "ticket-booking-api",
		})
	})

	return router
}

// WHY THIS STRUCTURE?
// ===================
// 1. API VERSIONING: All routes under /api/v1 for future compatibility
// 2. RESOURCE GROUPING: Related routes grouped together (movies, showtimes, bookings)
// 3. RESTful DESIGN: Standard HTTP methods (GET, POST, PUT, DELETE)
// 4. DEPENDENCY INJECTION: Handlers injected via RouterParams (provided by Uber Dig)
// 5. NESTED ROUTES: Related resources nested logically (movies/:id/showtimes)
//
// PRACTICE TEMPLATE:
// ==================
// Add these routes yourself:
//
// POST /api/v1/movies/:movieId/showtimes
// - Create a showtime for a specific movie
// - Alternative to POST /api/v1/showtimes with movieId in body
//
// GET /api/v1/showtimes/:id/seats
// - Get all seats (not just available) for a showtime
//
// GET /api/v1/bookings
// - List all bookings (with optional query params for filtering)
//
// POST /api/v1/auth/login
// POST /api/v1/auth/register
// - Add authentication endpoints (you'll need a new AuthHandler)
