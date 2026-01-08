# Practice Guide: Implementing User Management

This guide walks you through implementing a complete User feature following hexagonal architecture, dependency injection, and IoC principles.

## Step-by-Step Implementation

### Phase 1: Domain Layer (Core Business Logic)

#### Step 1: Define the User Entity
File: `internal/domain/user_template.go` → rename to `user.go`

```go
package domain

import "time"

type User struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Phone     string    `json:"phone"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

// Business logic: validation
func (u *User) IsValid() bool {
    return u.Name != "" && u.Email != ""
}

// Business logic: email update
func (u *User) UpdateEmail(newEmail string) error {
    if newEmail == "" {
        return ErrInvalidEmail
    }
    u.Email = newEmail
    u.UpdatedAt = time.Now()
    return nil
}
```

#### Step 2: Add User-related Errors
File: `internal/domain/errors.go`

Add these errors:
```go
var (
    // ... existing errors ...

    // User related errors
    ErrUserNotFound     = errors.New("user not found")
    ErrInvalidEmail     = errors.New("invalid email address")
    ErrInvalidUserData  = errors.New("invalid user data")
    ErrEmailAlreadyExists = errors.New("email already exists")
)
```

Update the helper functions:
```go
func IsNotFoundError(err error) bool {
    return errors.Is(err, ErrSeatNotFound) ||
        errors.Is(err, ErrBookingNotFound) ||
        errors.Is(err, ErrMovieNotFound) ||
        errors.Is(err, ErrShowtimeNotFound) ||
        errors.Is(err, ErrUserNotFound)  // Add this
}

func IsBusinessRuleError(err error) bool {
    return errors.Is(err, ErrSeatAlreadyBooked) ||
        // ... existing errors ...
        errors.Is(err, ErrInvalidEmail) ||         // Add this
        errors.Is(err, ErrInvalidUserData) ||      // Add this
        errors.Is(err, ErrEmailAlreadyExists)      // Add this
}
```

### Phase 2: Ports Layer (Interfaces)

#### Step 3: Define Repository Interface
File: `internal/ports/user_ports_template.go` → rename to part of `repositories.go` or keep separate

```go
package ports

import (
    "context"
    "github.com/vikas/ticket-booking/internal/domain"
)

type UserRepository interface {
    Create(ctx context.Context, user *domain.User) error
    GetByID(ctx context.Context, id string) (*domain.User, error)
    GetByEmail(ctx context.Context, email string) (*domain.User, error)
    GetAll(ctx context.Context) ([]*domain.User, error)
    Update(ctx context.Context, user *domain.User) error
    Delete(ctx context.Context, id string) error
}
```

#### Step 4: Define Service Interface
File: Add to `internal/ports/services.go`

```go
type UserService interface {
    RegisterUser(ctx context.Context, user *domain.User) error
    GetUser(ctx context.Context, userID string) (*domain.User, error)
    GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
    ListUsers(ctx context.Context) ([]*domain.User, error)
    UpdateUser(ctx context.Context, user *domain.User) error
    DeleteUser(ctx context.Context, userID string) error
}
```

### Phase 3: Core Layer (Business Logic)

#### Step 5: Implement User Service
File: `internal/core/user_service_template.go` → rename to `user_service.go`

```go
package core

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/vikas/ticket-booking/internal/domain"
    "github.com/vikas/ticket-booking/internal/ports"
)

type userService struct {
    userRepo ports.UserRepository
}

func NewUserService(userRepo ports.UserRepository) ports.UserService {
    return &userService{
        userRepo: userRepo,
    }
}

func (s *userService) RegisterUser(ctx context.Context, user *domain.User) error {
    // Validate
    if !user.IsValid() {
        return domain.ErrInvalidUserData
    }

    // Check if email exists
    existingUser, err := s.userRepo.GetByEmail(ctx, user.Email)
    if err == nil && existingUser != nil {
        return domain.ErrEmailAlreadyExists
    }

    // Generate ID and timestamps
    user.ID = uuid.New().String()
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()

    // Save
    if err := s.userRepo.Create(ctx, user); err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }

    return nil
}

func (s *userService) GetUser(ctx context.Context, userID string) (*domain.User, error) {
    user, err := s.userRepo.GetByID(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    return user, nil
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
    user, err := s.userRepo.GetByEmail(ctx, email)
    if err != nil {
        return nil, fmt.Errorf("failed to get user by email: %w", err)
    }
    return user, nil
}

func (s *userService) ListUsers(ctx context.Context) ([]*domain.User, error) {
    users, err := s.userRepo.GetAll(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to list users: %w", err)
    }
    return users, nil
}

func (s *userService) UpdateUser(ctx context.Context, user *domain.User) error {
    // Verify user exists
    if _, err := s.userRepo.GetByID(ctx, user.ID); err != nil {
        return fmt.Errorf("user not found: %w", err)
    }

    // Update timestamp
    user.UpdatedAt = time.Now()

    if err := s.userRepo.Update(ctx, user); err != nil {
        return fmt.Errorf("failed to update user: %w", err)
    }

    return nil
}

func (s *userService) DeleteUser(ctx context.Context, userID string) error {
    // Verify user exists
    if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
        return fmt.Errorf("user not found: %w", err)
    }

    if err := s.userRepo.Delete(ctx, userID); err != nil {
        return fmt.Errorf("failed to delete user: %w", err)
    }

    return nil
}
```

### Phase 4: Adapters Layer (Infrastructure)

#### Step 6: Implement In-Memory Repository
File: `internal/adapters/repository/memory/user_repository_template.go` → rename to `user_repository.go`

```go
package memory

import (
    "context"
    "sync"

    "github.com/vikas/ticket-booking/internal/domain"
    "github.com/vikas/ticket-booking/internal/ports"
)

type userRepository struct {
    mu    sync.RWMutex
    users map[string]*domain.User
}

func NewUserRepository() ports.UserRepository {
    return &userRepository{
        users: make(map[string]*domain.User),
    }
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    userCopy := *user
    r.users[user.ID] = &userCopy
    return nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    user, exists := r.users[id]
    if !exists {
        return nil, domain.ErrUserNotFound
    }

    userCopy := *user
    return &userCopy, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    for _, user := range r.users {
        if user.Email == email {
            userCopy := *user
            return &userCopy, nil
        }
    }

    return nil, domain.ErrUserNotFound
}

func (r *userRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    users := make([]*domain.User, 0, len(r.users))
    for _, user := range r.users {
        userCopy := *user
        users = append(users, &userCopy)
    }

    return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    if _, exists := r.users[user.ID]; !exists {
        return domain.ErrUserNotFound
    }

    userCopy := *user
    r.users[user.ID] = &userCopy
    return nil
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    if _, exists := r.users[id]; !exists {
        return domain.ErrUserNotFound
    }

    delete(r.users, id)
    return nil
}
```

#### Step 7: Implement HTTP Handler
File: `internal/adapters/http/handlers/user_handler_template.go` → rename to `user_handler.go`

```go
package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/vikas/ticket-booking/internal/domain"
    "github.com/vikas/ticket-booking/internal/ports"
)

type UserHandler struct {
    userService ports.UserService
}

func NewUserHandler(userService ports.UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
    }
}

type RegisterUserRequest struct {
    Name  string `json:"name" binding:"required"`
    Email string `json:"email" binding:"required,email"`
    Phone string `json:"phone"`
}

func (h *UserHandler) RegisterUser(c *gin.Context) {
    var req RegisterUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user := &domain.User{
        Name:  req.Name,
        Email: req.Email,
        Phone: req.Phone,
    }

    if err := h.userService.RegisterUser(c.Request.Context(), user); err != nil {
        statusCode := translateErrorToHTTPStatus(err)
        c.JSON(statusCode, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetUser(c *gin.Context) {
    userID := c.Param("id")

    user, err := h.userService.GetUser(c.Request.Context(), userID)
    if err != nil {
        statusCode := translateErrorToHTTPStatus(err)
        c.JSON(statusCode, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, user)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
    users, err := h.userService.ListUsers(c.Request.Context())
    if err != nil {
        statusCode := translateErrorToHTTPStatus(err)
        c.JSON(statusCode, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"users": users})
}

type UpdateUserRequest struct {
    ID    string `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email" binding:"email"`
    Phone string `json:"phone"`
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
    userID := c.Param("id")

    var req UpdateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    req.ID = userID

    user := &domain.User{
        ID:    req.ID,
        Name:  req.Name,
        Email: req.Email,
        Phone: req.Phone,
    }

    if err := h.userService.UpdateUser(c.Request.Context(), user); err != nil {
        statusCode := translateErrorToHTTPStatus(err)
        c.JSON(statusCode, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
    userID := c.Param("id")

    if err := h.userService.DeleteUser(c.Request.Context(), userID); err != nil {
        statusCode := translateErrorToHTTPStatus(err)
        c.JSON(statusCode, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}
```

### Phase 5: Wiring Everything Together

#### Step 8: Add Routes
File: `internal/adapters/http/router.go`

Update `RouterParams`:
```go
type RouterParams struct {
    MovieHandler    *handlers.MovieHandler
    ShowtimeHandler *handlers.ShowtimeHandler
    BookingHandler  *handlers.BookingHandler
    UserHandler     *handlers.UserHandler  // Add this
}
```

Add routes in `SetupRouter`:
```go
// User routes
users := v1.Group("/users")
{
    users.POST("", params.UserHandler.RegisterUser)      // POST /api/v1/users
    users.GET("", params.UserHandler.ListUsers)          // GET /api/v1/users
    users.GET("/:id", params.UserHandler.GetUser)        // GET /api/v1/users/:id
    users.PUT("/:id", params.UserHandler.UpdateUser)     // PUT /api/v1/users/:id
    users.DELETE("/:id", params.UserHandler.DeleteUser)  // DELETE /api/v1/users/:id

    // This route already exists - keep it!
    users.GET("/:userId/bookings", params.BookingHandler.GetUserBookings)
}
```

#### Step 9: Register with Dig
File: `cmd/api/main.go`

Add to `buildContainer` function:
```go
// After registering other repositories
if err := container.Provide(memory.NewUserRepository); err != nil {
    return fmt.Errorf("failed to provide UserRepository: %w", err)
}

// After registering other services
if err := container.Provide(core.NewUserService); err != nil {
    return fmt.Errorf("failed to provide UserService: %w", err)
}

// After registering other handlers
if err := container.Provide(handlers.NewUserHandler); err != nil {
    return fmt.Errorf("failed to provide UserHandler: %w", err)
}
```

### Phase 6: Testing

#### Step 10: Build and Run
```bash
cd ticket-booking
go run cmd/api/main.go
```

#### Step 11: Test with curl

**Register a user:**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890"
  }'
```

**List all users:**
```bash
curl http://localhost:8080/api/v1/users
```

**Get a specific user:**
```bash
curl http://localhost:8080/api/v1/users/{user_id}
```

**Update a user:**
```bash
curl -X PUT http://localhost:8080/api/v1/users/{user_id} \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "email": "john.updated@example.com",
    "phone": "+1234567890"
  }'
```

**Delete a user:**
```bash
curl -X DELETE http://localhost:8080/api/v1/users/{user_id}
```

## What You've Learned

By implementing this feature, you've practiced:

1. **Hexagonal Architecture**: Separated domain, ports, core, and adapters
2. **Dependency Injection**: Services and handlers receive dependencies via constructors
3. **Inversion of Control**: Components depend on interfaces, not concrete types
4. **Uber Dig**: Automatic dependency resolution and wiring
5. **RESTful API Design**: Standard CRUD endpoints
6. **Error Handling**: Domain errors translated to HTTP status codes
7. **Concurrency Safety**: Using mutexes in repositories
8. **Clean Code**: Each layer has a clear responsibility

## Next Challenges

1. **Add Password Field**: Implement password hashing with bcrypt
2. **Add Authentication**: Create login endpoint with JWT tokens
3. **Add Validation**: More complex email validation, phone number formats
4. **Add Pagination**: Support `?page=1&limit=10` in ListUsers
5. **Add Filtering**: Support `?email=john@example.com` in ListUsers
6. **Cross-Service Logic**: Prevent deleting users with active bookings
7. **Unit Tests**: Mock repositories and test services
8. **Integration Tests**: Test the full HTTP → Service → Repository flow

## Reference

Refer back to the existing implementations:
- Movie entity and service for simple CRUD operations
- Booking service for complex operations with multiple dependencies
- All handlers follow the same pattern

Happy coding! 🚀
