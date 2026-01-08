package domain

import "errors"

// Domain errors represent business rule violations
// In hexagonal architecture, these errors are defined in the domain layer
// and can be used by both the core business logic and the adapters

var (
	// Seat related errors
	ErrSeatNotFound        = errors.New("seat not found")
	ErrSeatAlreadyBooked   = errors.New("seat is already booked")
	ErrSeatNotAvailable    = errors.New("seat is not available for booking")

	// Booking related errors
	ErrBookingNotFound       = errors.New("booking not found")
	ErrCannotCancelBooking   = errors.New("booking cannot be cancelled")
	ErrInvalidBookingStatus  = errors.New("invalid booking status for this operation")
	ErrNoSeatsSelected       = errors.New("no seats selected for booking")

	// Movie/Showtime related errors
	ErrMovieNotFound    = errors.New("movie not found")
	ErrShowtimeNotFound = errors.New("showtime not found")
	ErrInvalidShowtime  = errors.New("invalid showtime")

	// General errors
	ErrInvalidInput = errors.New("invalid input provided")
)

// IsNotFoundError checks if an error is a "not found" type error
// This helper function can be useful in adapters to determine HTTP status codes
func IsNotFoundError(err error) bool {
	return errors.Is(err, ErrSeatNotFound) ||
		errors.Is(err, ErrBookingNotFound) ||
		errors.Is(err, ErrMovieNotFound) ||
		errors.Is(err, ErrShowtimeNotFound)
}

// IsBusinessRuleError checks if an error is a business rule violation
// These typically result in 400 Bad Request responses in HTTP adapters
func IsBusinessRuleError(err error) bool {
	return errors.Is(err, ErrSeatAlreadyBooked) ||
		errors.Is(err, ErrSeatNotAvailable) ||
		errors.Is(err, ErrCannotCancelBooking) ||
		errors.Is(err, ErrInvalidBookingStatus) ||
		errors.Is(err, ErrNoSeatsSelected) ||
		errors.Is(err, ErrInvalidShowtime) ||
		errors.Is(err, ErrInvalidInput)
}
