package domain

import "time"

// Movie represents a movie entity in our domain
// In hexagonal architecture, domain entities are the core of your application
// They contain business logic and are independent of any external frameworks or libraries
type Movie struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Duration    int       `json:"duration"` // Duration in minutes
	ReleaseDate time.Time `json:"release_date"`
	Genre       string    `json:"genre"`
	Rating      float64   `json:"rating"` // Rating out of 10
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Showtime represents a specific showing of a movie at a particular time
// This is also a domain entity that encapsulates business rules
type Showtime struct {
	ID         string    `json:"id"`
	MovieID    string    `json:"movie_id"`
	Screen     string    `json:"screen"`     // e.g., "Screen 1", "IMAX Screen"
	StartTime  time.Time `json:"start_time"` // When the movie starts
	EndTime    time.Time `json:"end_time"`   // When the movie ends
	Price      float64   `json:"price"`      // Ticket price for this showtime
	TotalSeats int       `json:"total_seats"`
	CreatedAt  time.Time `json:"created_at"`
}

// Seat represents an individual seat in a showtime
// This demonstrates how domain entities can have business logic methods
type Seat struct {
	ID         string `json:"id"`
	ShowtimeID string `json:"showtime_id"`
	SeatNumber string `json:"seat_number"` // e.g., "A1", "B5"
	IsBooked   bool   `json:"is_booked"`
	BookedBy   string `json:"booked_by,omitempty"` // User ID who booked the seat
}

// IsAvailable checks if a seat can be booked
// This is a business rule: a seat is available if it's not already booked
// In hexagonal architecture, we keep business rules in the domain layer
func (s *Seat) IsAvailable() bool {
	return !s.IsBooked
}

// Book marks a seat as booked by a specific user
// This encapsulates the business logic of booking a seat
func (s *Seat) Book(userID string) error {
	// Business rule: cannot book an already booked seat
	if s.IsBooked {
		return ErrSeatAlreadyBooked
	}

	s.IsBooked = true
	s.BookedBy = userID
	return nil
}

// Release frees up a booked seat (for cancellations)
func (s *Seat) Release() {
	s.IsBooked = false
	s.BookedBy = ""
}
