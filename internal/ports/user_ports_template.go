package ports

// import (
// 	"context"
// 	"github.com/vikassharma-30/ticket-booking/internal/domain"
// )

// PRACTICE TEMPLATE: User Ports (Interfaces)
// ===========================================
// This is a template for you to define User-related interfaces
// Follow the patterns from repositories.go and services.go

// TODO: Define UserRepository interface (SECONDARY PORT)
//
// This interface should define how to persist and retrieve users
// Methods to implement:
// - Create(ctx context.Context, user *domain.User) error
// - GetByID(ctx context.Context, id string) (*domain.User, error)
// - GetByEmail(ctx context.Context, email string) (*domain.User, error)
// - GetAll(ctx context.Context) ([]*domain.User, error)
// - Update(ctx context.Context, user *domain.User) error
// - Delete(ctx context.Context, id string) error
//
// type UserRepository interface {
//     // Add methods here
// }

// TODO: Define UserService interface (PRIMARY PORT)
//
// This interface should define user-related business operations
// Methods to implement:
// - RegisterUser(ctx context.Context, user *domain.User) error
// - GetUser(ctx context.Context, userID string) (*domain.User, error)
// - GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
// - ListUsers(ctx context.Context) ([]*domain.User, error)
// - UpdateUser(ctx context.Context, user *domain.User) error
// - DeleteUser(ctx context.Context, userID string) error
// - AuthenticateUser(ctx context.Context, email, password string) (*domain.User, error) // Optional: if you add passwords
//
// type UserService interface {
//     // Add methods here
// }

// HINTS:
// 1. Repository interfaces define data access (how to store/retrieve)
// 2. Service interfaces define use cases (business operations)
// 3. Services orchestrate repositories and domain entities
// 4. All methods should take context.Context as first parameter
// 5. Return appropriate domain errors (ErrUserNotFound, etc.)

// NEXT STEPS:
// 1. Implement UserRepository in adapters/repository/memory/user_repository_template.go
// 2. Implement UserService in core/user_service_template.go
// 3. Create UserHandler in adapters/http/handlers/user_handler_template.go
// 4. Register everything in cmd/api/main.go
