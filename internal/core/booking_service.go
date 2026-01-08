package core

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vikassharma-30/ticket-booking/internal/domain"
	"github.com/vikassharma-30/ticket-booking/internal/ports"
)

// CORE BUSINESS LOGIC (APPLICATION LAYER)
// ========================================
// This package contains the implementation of our business use cases.
// It orchestrates domain entities and repositories to fulfill business requirements.
//
// KEY PRINCIPLES DEMONSTRATED HERE:
// 1. DEPENDENCY INVERSION: We depend on ports.BookingRepository interface, not concrete implementation
// 2. INVERSION OF CONTROL: Dependencies are injected via constructor, not created inside
// 3. SEPARATION OF CONCERNS: Business logic is isolated from infrastructure concerns

// bookingService is the concrete implementation of ports.BookingService
// Notice the lowercase 'b' - this struct is not exported
// Only the interface (ports.BookingService) is exposed to other packages
type bookingService struct {
	// These are the DEPENDENCIES of our service
	// Notice they are all INTERFACES (ports), not concrete types
	// This is DEPENDENCY INVERSION in action!
	bookingRepo  ports.BookingRepository
	seatRepo     ports.SeatRepository
	showtimeRepo ports.ShowtimeRepository
}

// NewBookingService creates a new booking service instance
// This is a CONSTRUCTOR function that enables DEPENDENCY INJECTION
// All dependencies are passed as parameters (INVERSION OF CONTROL)
//
// In traditional approaches, you might see:
//   bookingRepo := memory.NewBookingRepository() // BAD - tight coupling
//
// With IoC, the caller (Uber Dig) provides the dependencies:
//   service := NewBookingService(bookingRepo, seatRepo, showtimeRepo) // GOOD
//
// This function will be registered with Uber Dig container
func NewBookingService(
	bookingRepo ports.BookingRepository,
	seatRepo ports.SeatRepository,
	showtimeRepo ports.ShowtimeRepository,
) ports.BookingService {
	return &bookingService{
		bookingRepo:  bookingRepo,
		seatRepo:     seatRepo,
		showtimeRepo: showtimeRepo,
	}
}

// CreateBooking implements the booking creation use case
// This demonstrates how business logic orchestrates multiple repositories
func (s *bookingService) CreateBooking(ctx context.Context, userID, showtimeID string, seatIDs []string) (*domain.Booking, error) {
	// Step 1: Validate input
	if len(seatIDs) == 0 {
		return nil, domain.ErrNoSeatsSelected
	}

	// Step 2: Verify showtime exists and get pricing information
	showtime, err := s.showtimeRepo.GetByID(ctx, showtimeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get showtime: %w", err)
	}

	// Step 3: Validate and book all seats
	// In a real system with concurrent bookings, you'd want to use database transactions
	// to ensure atomicity (all seats booked or none)
	var bookedSeats []*domain.Seat
	for _, seatID := range seatIDs {
		seat, err := s.seatRepo.GetByID(ctx, seatID)
		if err != nil {
			// Rollback: release any seats we already booked
			s.rollbackSeats(ctx, bookedSeats)
			return nil, fmt.Errorf("failed to get seat %s: %w", seatID, err)
		}

		// Verify seat belongs to the correct showtime
		if seat.ShowtimeID != showtimeID {
			s.rollbackSeats(ctx, bookedSeats)
			return nil, fmt.Errorf("seat %s does not belong to showtime %s", seatID, showtimeID)
		}

		// Try to book the seat (domain logic handles availability check)
		if err := seat.Book(userID); err != nil {
			// If booking fails, rollback previous bookings
			s.rollbackSeats(ctx, bookedSeats)
			return nil, fmt.Errorf("failed to book seat %s: %w", seatID, err)
		}

		// Update seat in repository
		if err := s.seatRepo.Update(ctx, seat); err != nil {
			s.rollbackSeats(ctx, bookedSeats)
			return nil, fmt.Errorf("failed to update seat %s: %w", seatID, err)
		}

		bookedSeats = append(bookedSeats, seat)
	}

	// Step 4: Create the booking entity
	booking := &domain.Booking{
		ID:         uuid.New().String(),
		UserID:     userID,
		ShowtimeID: showtimeID,
		SeatIDs:    seatIDs,
		Status:     domain.BookingStatusPending, // Starts as pending until payment
		BookedAt:   time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Calculate total price using domain logic
	booking.CalculateTotalPrice(showtime.Price)

	// Step 5: Persist the booking
	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		// If booking creation fails, rollback seat bookings
		s.rollbackSeats(ctx, bookedSeats)
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	return booking, nil
}

// rollbackSeats is a helper function to release seats if booking fails
// This demonstrates error handling and maintaining data consistency
func (s *bookingService) rollbackSeats(ctx context.Context, seats []*domain.Seat) {
	for _, seat := range seats {
		seat.Release()
		// Note: In production, you should log errors here but not fail the rollback
		_ = s.seatRepo.Update(ctx, seat)
	}
}

// GetBooking retrieves a booking by ID
func (s *bookingService) GetBooking(ctx context.Context, bookingID string) (*domain.Booking, error) {
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	return booking, nil
}

// GetUserBookings retrieves all bookings for a user
func (s *bookingService) GetUserBookings(ctx context.Context, userID string) ([]*domain.Booking, error) {
	bookings, err := s.bookingRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user bookings: %w", err)
	}
	return bookings, nil
}

// CancelBooking cancels a booking and releases the seats
func (s *bookingService) CancelBooking(ctx context.Context, bookingID string) error {
	// Step 1: Get the booking
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking: %w", err)
	}

	// Step 2: Use domain logic to check if cancellation is allowed
	if err := booking.Cancel(); err != nil {
		return err // Domain error is returned directly
	}

	// Step 3: Release all booked seats
	for _, seatID := range booking.SeatIDs {
		seat, err := s.seatRepo.GetByID(ctx, seatID)
		if err != nil {
			// Log error but continue with other seats
			continue
		}

		seat.Release()
		if err := s.seatRepo.Update(ctx, seat); err != nil {
			// In production, you might want to handle this more carefully
			return fmt.Errorf("failed to release seat %s: %w", seatID, err)
		}
	}

	// Step 4: Update booking status
	if err := s.bookingRepo.Update(ctx, booking); err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	return nil
}

// ConfirmBooking confirms a pending booking (typically after payment)
func (s *bookingService) ConfirmBooking(ctx context.Context, bookingID string) error {
	// Get the booking
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking: %w", err)
	}

	// Use domain logic to confirm
	if err := booking.Confirm(); err != nil {
		return err
	}

	// Persist the change
	if err := s.bookingRepo.Update(ctx, booking); err != nil {
		return fmt.Errorf("failed to update booking: %w", err)
	}

	return nil
}

// KEY TAKEAWAYS:
// ==============
// 1. Service depends on INTERFACES (ports), not concrete implementations
// 2. Dependencies are INJECTED via constructor (NewBookingService)
// 3. Business logic is isolated from infrastructure concerns
// 4. Domain entities encapsulate business rules (seat.Book, booking.Cancel)
// 5. Service orchestrates domain entities and repositories
// 6. Error handling maintains data consistency (rollback on failure)
