package domain

// PRACTICE TEMPLATE: User Entity
// ===============================
// This is a template for you to implement a User entity
// Follow the patterns you've learned from Movie and Booking entities

// TODO: Implement the User entity
// Requirements:
// - ID (string)
// - Name (string)
// - Email (string)
// - Phone (string)
// - CreatedAt (time.Time)
// - UpdatedAt (time.Time)
//
// type User struct {
//     // Add fields here
// }

// TODO: Implement business logic methods
//
// IsValid checks if user data is valid
// Business rules:
// - Email must not be empty
// - Name must not be empty
// Returns true if valid, false otherwise
//
// func (u *User) IsValid() bool {
//     // Implement validation logic
// }

// TODO: Implement UpdateEmail method
//
// UpdateEmail updates the user's email and UpdatedAt timestamp
// Business rule: Email must not be empty
// Returns error if email is invalid
//
// func (u *User) UpdateEmail(newEmail string) error {
//     // Implement email update logic
// }

// HINTS:
// 1. Look at domain/movie.go and domain/booking.go for reference
// 2. Keep business logic in the domain layer
// 3. Return domain errors (define them in domain/errors.go)
// 4. Don't add any dependencies on external libraries

// TODO: Add user-related errors to domain/errors.go
// var (
//     ErrUserNotFound = errors.New("user not found")
//     ErrInvalidEmail = errors.New("invalid email address")
//     ErrInvalidUserData = errors.New("invalid user data")
// )
