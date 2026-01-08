package memory

// import (
// 	"context"
// 	"sync"
//
// 	"github.com/vikassharma-30/ticket-booking/internal/domain"
// 	"github.com/vikassharma-30/ticket-booking/internal/ports"
// )

// PRACTICE TEMPLATE: In-Memory User Repository
// =============================================
// This is a template for implementing the UserRepository interface
// Follow the patterns from movie_repository.go and booking_repository.go

// TODO: Implement userRepository struct
//
// Requirements:
// - Should implement ports.UserRepository interface
// - Use sync.RWMutex for thread safety
// - Use map[string]*domain.User for in-memory storage
//
// type userRepository struct {
//     mu    sync.RWMutex
//     users map[string]*domain.User  // ID -> User
// }

// TODO: Implement constructor function
//
// This function will be registered with Uber Dig
//
// func NewUserRepository() ports.UserRepository {
//     return &userRepository{
//         users: make(map[string]*domain.User),
//     }
// }

// TODO: Implement Create method
//
// Create adds a new user to the in-memory store
// Remember to:
// - Lock the mutex (r.mu.Lock())
// - Make a copy of the user to prevent external modifications
// - Store in the map
// - Unlock when done (defer r.mu.Unlock())
//
// func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
//     // Implement creation logic
//     return nil
// }

// TODO: Implement GetByID method
//
// GetByID retrieves a user by ID
// Remember to:
// - Use RLock for reads (r.mu.RLock())
// - Check if user exists
// - Return domain.ErrUserNotFound if not found
// - Return a copy of the user
//
// func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
//     // Implement retrieval logic
//     return nil, nil
// }

// TODO: Implement GetByEmail method
//
// GetByEmail retrieves a user by email address
// This requires iterating through all users
// Remember to:
// - Use RLock for reads
// - Iterate through the map to find matching email
// - Return domain.ErrUserNotFound if not found
// - Return a copy of the user
//
// func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
//     // Implement email lookup logic
//     return nil, nil
// }

// TODO: Implement GetAll method
//
// GetAll retrieves all users
// Remember to:
// - Use RLock for reads
// - Return copies of all users
// - Return empty slice if no users exist
//
// func (r *userRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
//     // Implement list logic
//     return nil, nil
// }

// TODO: Implement Update method
//
// Update modifies an existing user
// Remember to:
// - Use Lock for writes
// - Check if user exists
// - Store a copy to prevent external modifications
//
// func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
//     // Implement update logic
//     return nil
// }

// TODO: Implement Delete method
//
// Delete removes a user from the store
// Remember to:
// - Use Lock for writes
// - Check if user exists
// - Use delete() to remove from map
//
// func (r *userRepository) Delete(ctx context.Context, id string) error {
//     // Implement deletion logic
//     return nil
// }

// HINTS:
// 1. Always lock before accessing the map
// 2. Use RLock for reads (multiple readers allowed)
// 3. Use Lock for writes (exclusive access)
// 4. Always return copies, never pointers to internal data
// 5. Return appropriate domain errors

// CONCURRENCY EXAMPLE:
//
// func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
//     r.mu.RLock()
//     defer r.mu.RUnlock()
//
//     user, exists := r.users[id]
//     if !exists {
//         return nil, domain.ErrUserNotFound
//     }
//
//     // Make a copy to prevent external modifications
//     userCopy := *user
//     return &userCopy, nil
// }

// WHY COPY?
// =========
// If we return the original pointer, callers could modify the data
// directly in our map, bypassing our mutex protection!
//
// BAD:  return user, nil          // Caller can modify internal state
// GOOD: return &userCopy, nil     // Caller gets independent copy
