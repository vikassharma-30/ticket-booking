package handlers

// import (
// 	"net/http"
//
// 	"github.com/gin-gonic/gin"
// 	"github.com/vikassharma-30/ticket-booking/internal/domain"
// 	"github.com/vikassharma-30/ticket-booking/internal/ports"
// )

// PRACTICE TEMPLATE: User HTTP Handler
// =====================================
// This is a template for implementing the UserHandler
// Follow the patterns from booking_handler.go and movie_handler.go

// TODO: Implement UserHandler struct
//
// Requirements:
// - Should depend on ports.UserService (not concrete implementation)
// - Service will be injected via constructor
//
// type UserHandler struct {
//     userService ports.UserService
// }

// TODO: Implement constructor function
//
// This function will be registered with Uber Dig
// Dig will automatically inject the service dependency
//
// func NewUserHandler(userService ports.UserService) *UserHandler {
//     return &UserHandler{
//         userService: userService,
//     }
// }

// TODO: Define RegisterUserRequest struct
//
// This represents the HTTP request body for user registration
// Use struct tags for JSON and validation
//
// type RegisterUserRequest struct {
//     Name  string `json:"name" binding:"required"`
//     Email string `json:"email" binding:"required,email"`
//     Phone string `json:"phone"`
// }

// TODO: Implement RegisterUser handler
//
// RegisterUser handles POST /users
// Steps:
// 1. Parse request body (c.ShouldBindJSON)
// 2. Create domain.User entity
// 3. Call service.RegisterUser
// 4. Handle errors (use translateErrorToHTTPStatus)
// 5. Return response (c.JSON with appropriate status)
//
// func (h *UserHandler) RegisterUser(c *gin.Context) {
//     // Implement registration handler
// }

// TODO: Implement GetUser handler
//
// GetUser handles GET /users/:id
// Steps:
// 1. Get user ID from path (c.Param("id"))
// 2. Call service.GetUser
// 3. Handle errors
// 4. Return user (c.JSON)
//
// func (h *UserHandler) GetUser(c *gin.Context) {
//     // Implement get user handler
// }

// TODO: Implement ListUsers handler
//
// ListUsers handles GET /users
// Similar to ListMovies in movie_handler.go
//
// func (h *UserHandler) ListUsers(c *gin.Context) {
//     // Implement list users handler
// }

// TODO: Implement UpdateUser handler
//
// UpdateUser handles PUT /users/:id
// Remember to ensure ID in path matches ID in request body
//
// type UpdateUserRequest struct {
//     ID    string `json:"id"`
//     Name  string `json:"name"`
//     Email string `json:"email" binding:"email"`
//     Phone string `json:"phone"`
// }
//
// func (h *UserHandler) UpdateUser(c *gin.Context) {
//     // Implement update user handler
// }

// TODO: Implement DeleteUser handler
//
// DeleteUser handles DELETE /users/:id
//
// func (h *UserHandler) DeleteUser(c *gin.Context) {
//     // Implement delete user handler
// }

// HINTS:
// 1. Handler translates between HTTP and domain layers
// 2. Use c.ShouldBindJSON() to parse request body
// 3. Use c.Param() to get path parameters
// 4. Use c.Query() to get query parameters
// 5. Use translateErrorToHTTPStatus() to map domain errors to HTTP status codes
// 6. Return JSON responses with c.JSON()
// 7. Don't put business logic here - call the service

// EXAMPLE IMPLEMENTATION:
//
// func (h *UserHandler) GetUser(c *gin.Context) {
//     userID := c.Param("id")
//
//     user, err := h.userService.GetUser(c.Request.Context(), userID)
//     if err != nil {
//         statusCode := translateErrorToHTTPStatus(err)
//         c.JSON(statusCode, gin.H{"error": err.Error()})
//         return
//     }
//
//     c.JSON(http.StatusOK, user)
// }

// HTTP STATUS CODES:
// ==================
// - 200 OK: Successful GET, PUT
// - 201 Created: Successful POST
// - 204 No Content: Successful DELETE
// - 400 Bad Request: Invalid input, business rule violation
// - 404 Not Found: Resource not found
// - 500 Internal Server Error: Unexpected errors

// AFTER IMPLEMENTATION:
// =====================
// 1. Add routes to adapters/http/router.go
// 2. Register handler in cmd/api/main.go with container.Provide(handlers.NewUserHandler)
// 3. Test with curl or Postman
