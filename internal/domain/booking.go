package domain

import "time"

// BookingStatus represents the state of a booking
// Using typed constants is a good practice for representing state in domain models
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"   // Payment not yet completed
	BookingStatusConfirmed BookingStatus = "confirmed" // Payment completed
	BookingStatusCancelled BookingStatus = "cancelled" // Booking was cancelled
)

// Booking represents a ticket booking in our system
// This is an aggregate root in Domain-Driven Design terminology
// It contains the complete information about a user's booking
type Booking struct {
	ID         string        `json:"id"`
	UserID     string        `json:"user_id"`      // Who made the booking
	ShowtimeID string        `json:"showtime_id"`  // Which showtime is booked
	SeatIDs    []string      `json:"seat_ids"`     // Which seats are booked
	TotalPrice float64       `json:"total_price"`  // Total amount paid
	Status     BookingStatus `json:"status"`       // Current status of booking
	BookedAt   time.Time     `json:"booked_at"`    // When booking was made
	UpdatedAt  time.Time     `json:"updated_at"`   // Last update time
}

// CanBeCancelled checks if a booking can be cancelled
// Business rule: only pending or confirmed bookings can be cancelled
// This demonstrates how business logic lives in the domain layer
func (b *Booking) CanBeCancelled() bool {
	return b.Status == BookingStatusPending || b.Status == BookingStatusConfirmed
}

// Cancel cancels a booking
// Returns an error if the booking cannot be cancelled
func (b *Booking) Cancel() error {
	if !b.CanBeCancelled() {
		return ErrCannotCancelBooking
	}

	b.Status = BookingStatusCancelled
	b.UpdatedAt = time.Now()
	return nil
}

// Confirm confirms a pending booking
// This would typically be called after payment is processed
func (b *Booking) Confirm() error {
	if b.Status != BookingStatusPending {
		return ErrInvalidBookingStatus
	}

	b.Status = BookingStatusConfirmed
	b.UpdatedAt = time.Now()
	return nil
}

// CalculateTotalPrice calculates the total price for the booking
// Business logic: total price = number of seats × price per seat
func (b *Booking) CalculateTotalPrice(pricePerSeat float64) {
	b.TotalPrice = float64(len(b.SeatIDs)) * pricePerSeat
}
