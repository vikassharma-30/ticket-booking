package core

// import (
// 	"context"
// 	"fmt"
// 	"time"
//
// 	"github.com/google/uuid"
// 	"github.com/vikassharma-30/ticket-booking/internal/domain"
// 	"github.com/vikassharma-30/ticket-booking/internal/ports"
// )

// PRACTICE TEMPLATE: User Service Implementation
// ===============================================
// This is a template for implementing the UserService interface
// Follow the patterns from booking_service.go and movie_service.go

// TODO: Implement userService struct
//
// Requirements:
// - Should implement ports.UserService interface
// - Should depend on ports.UserRepository (DEPENDENCY INVERSION)
// - Repository should be injected via constructor (INVERSION OF CONTROL)
//
// type userService struct {
//     userRepo ports.UserRepository
// }

// TODO: Implement constructor function
//
// This function will be registered with Uber Dig
// Dig will automatically inject the repository dependency
//
// func NewUserService(userRepo ports.UserRepository) ports.UserService {
//     return &userService{
//         userRepo: userRepo,
//     }
// }

// TODO: Implement RegisterUser method
//
// RegisterUser creates a new user in the system
// Steps:
// 1. Validate user data (use domain method if you created one)
// 2. Check if email already exists (business rule: emails must be unique)
// 3. Generate ID (use uuid.New().String())
// 4. Set timestamps (CreatedAt, UpdatedAt)
// 5. Save to repository
//
// func (s *userService) RegisterUser(ctx context.Context, user *domain.User) error {
//     // Implement registration logic
//     return nil
// }

// TODO: Implement GetUser method
//
// GetUser retrieves a user by ID
//
// func (s *userService) GetUser(ctx context.Context, userID string) (*domain.User, error) {
//     // Implement retrieval logic
//     return nil, nil
// }

// TODO: Implement GetUserByEmail method
//
// GetUserByEmail retrieves a user by email address
// This is useful for login functionality
//
// func (s *userService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
//     // Implement email lookup logic
//     return nil, nil
// }

// TODO: Implement ListUsers method
//
// ListUsers retrieves all users
//
// func (s *userService) ListUsers(ctx context.Context) ([]*domain.User, error) {
//     // Implement list logic
//     return nil, nil
// }

// TODO: Implement UpdateUser method
//
// UpdateUser updates an existing user
// Business rules:
// - User must exist
// - Email must be unique (if changed)
// - Update the UpdatedAt timestamp
//
// func (s *userService) UpdateUser(ctx context.Context, user *domain.User) error {
//     // Implement update logic
//     return nil
// }

// TODO: Implement DeleteUser method
//
// DeleteUser removes a user
// Business rule: You might want to check if user has active bookings
// (This demonstrates cross-service dependencies)
//
// func (s *userService) DeleteUser(ctx context.Context, userID string) error {
//     // Implement deletion logic
//     return nil
// }

// HINTS:
// 1. Service orchestrates domain entities and repositories
// 2. Business validation happens here
// 3. Don't handle HTTP concerns (status codes, JSON) - that's the handler's job
// 4. Return domain errors, not HTTP errors
// 5. Use fmt.Errorf to wrap errors with context
// 6. Example: fmt.Errorf("failed to create user: %w", err)

// TESTING:
// You can test this service by mocking ports.UserRepository
// See the README for testing strategy examples
