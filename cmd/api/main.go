package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"go.uber.org/dig"

	// Import our packages
	"github.com/vikassharma-30/ticket-booking/internal/adapters/http"
	"github.com/vikassharma-30/ticket-booking/internal/adapters/http/handlers"
	"github.com/vikassharma-30/ticket-booking/internal/adapters/repository/memory"
	"github.com/vikassharma-30/ticket-booking/internal/core"
)

// UBER DIG AND DEPENDENCY INJECTION
// ==================================
// Uber Dig is a dependency injection container for Go.
// It automatically resolves and injects dependencies based on types.
//
// KEY CONCEPTS:
// 1. PROVIDER: A function that creates a dependency (e.g., NewMovieRepository)
// 2. CONTAINER: Manages all providers and their dependencies
// 3. INVOKE: Calls a function and injects its dependencies automatically
//
// HOW IT WORKS:
// - You register providers (constructor functions) with the container
// - Dig analyzes each provider's parameters and return types
// - When you invoke a function, Dig automatically creates and injects all dependencies
// - Dependencies are created lazily (only when needed)
// - By default, dependencies are singletons (created once, reused everywhere)

func main() {
	// Create a new Dig container
	// This container will manage all our dependencies
	container := dig.New()

	// Register all providers (constructor functions) with the container
	// Dig will analyze their types and automatically wire them together
	if err := buildContainer(container); err != nil {
		log.Fatalf("Failed to build container: %v", err)
	}

	// Invoke the run function with dependency injection
	// Dig will automatically provide the *gin.Engine dependency
	if err := container.Invoke(run); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}

// buildContainer registers all providers with the Dig container
// This is where INVERSION OF CONTROL happens:
// - We tell Dig HOW to create each dependency
// - Dig figures out the order and wiring automatically
// - Each component depends on INTERFACES, not concrete types
func buildContainer(container *dig.Container) error {
	// STEP 1: Register repository providers (SECONDARY ADAPTERS)
	// These implement the ports.XxxRepository interfaces
	// Notice: we register the constructor function, not the actual instance
	// Dig will call these functions when needed and cache the results

	if err := container.Provide(memory.NewMovieRepository); err != nil {
		return fmt.Errorf("failed to provide MovieRepository: %w", err)
	}

	if err := container.Provide(memory.NewShowtimeRepository); err != nil {
		return fmt.Errorf("failed to provide ShowtimeRepository: %w", err)
	}

	if err := container.Provide(memory.NewSeatRepository); err != nil {
		return fmt.Errorf("failed to provide SeatRepository: %w", err)
	}

	if err := container.Provide(memory.NewBookingRepository); err != nil {
		return fmt.Errorf("failed to provide BookingRepository: %w", err)
	}

	// STEP 2: Register service providers (CORE BUSINESS LOGIC)
	// These implement the ports.XxxService interfaces
	// Dig will automatically inject their repository dependencies!
	// For example:
	// - NewMovieService needs ports.MovieRepository
	// - Dig sees we registered memory.NewMovieRepository which returns ports.MovieRepository
	// - Dig automatically calls memory.NewMovieRepository() and passes result to NewMovieService

	if err := container.Provide(core.NewMovieService); err != nil {
		return fmt.Errorf("failed to provide MovieService: %w", err)
	}

	if err := container.Provide(core.NewShowtimeService); err != nil {
		return fmt.Errorf("failed to provide ShowtimeService: %w", err)
	}

	if err := container.Provide(core.NewBookingService); err != nil {
		return fmt.Errorf("failed to provide BookingService: %w", err)
	}

	// STEP 3: Register handler providers (PRIMARY ADAPTERS)
	// These handle HTTP requests and use the services
	// Again, Dig automatically injects their service dependencies!

	if err := container.Provide(handlers.NewMovieHandler); err != nil {
		return fmt.Errorf("failed to provide MovieHandler: %w", err)
	}

	if err := container.Provide(handlers.NewShowtimeHandler); err != nil {
		return fmt.Errorf("failed to provide ShowtimeHandler: %w", err)
	}

	if err := container.Provide(handlers.NewBookingHandler); err != nil {
		return fmt.Errorf("failed to provide BookingHandler: %w", err)
	}

	// STEP 4: Register router provider
	// This needs all three handlers, which Dig will inject automatically
	// Notice how SetupRouter takes a RouterParams struct with all handlers
	// Dig is smart enough to create this struct and populate it!

	if err := container.Provide(http.SetupRouter); err != nil {
		return fmt.Errorf("failed to provide Router: %w", err)
	}

	return nil
}

// run is the main application function
// Its parameters are automatically injected by Dig
// When we call container.Invoke(run), Dig:
// 1. Sees run needs a *gin.Engine
// 2. Looks for a provider that returns *gin.Engine (http.SetupRouter)
// 3. Sees SetupRouter needs RouterParams with three handlers
// 4. Creates each handler (which need services)
// 5. Creates each service (which need repositories)
// 6. Creates each repository
// 7. Wires everything together and calls run!
//
// THIS IS THE MAGIC OF DEPENDENCY INJECTION!
func run(router *gin.Engine) error {
	// At this point, everything is wired up:
	// - Repositories are created
	// - Services are created with repository dependencies
	// - Handlers are created with service dependencies
	// - Router is configured with all routes pointing to handlers
	//
	// All of this happened automatically through Dig!

	fmt.Println("🎬 Ticket Booking System Starting...")
	fmt.Println("📋 Architecture: Hexagonal (Ports & Adapters)")
	fmt.Println("💉 DI Container: Uber Dig")
	fmt.Println("🌐 HTTP Framework: Gin")
	fmt.Println("💾 Storage: In-Memory")
	fmt.Println()
	fmt.Println("Server starting on :8080...")
	fmt.Println("Health check: http://localhost:8080/health")
	fmt.Println("API Base URL: http://localhost:8080/api/v1")

	// Start the HTTP server
	return router.Run(":8080")
}

// DEPENDENCY FLOW (automatically handled by Dig):
// =================================================
//
// HTTP Request → Gin Router
//     ↓
// BookingHandler (depends on ports.BookingService)
//     ↓
// bookingService (depends on ports.BookingRepository, ports.SeatRepository, ports.ShowtimeRepository)
//     ↓
// memory repositories (implement the port interfaces)
//     ↓
// In-memory storage
//
// THE BEAUTY OF THIS ARCHITECTURE:
// ================================
// 1. Each layer only knows about the layer below through INTERFACES (ports)
// 2. Dependencies flow INWARD (from adapters to core)
// 3. The core business logic is completely independent of:
//    - HTTP framework (Gin)
//    - Storage implementation (in-memory)
//    - Dependency injection framework (Dig)
// 4. You can swap ANY adapter without changing the core:
//    - Change HTTP → gRPC: Only change adapters/http → adapters/grpc
//    - Change Storage → PostgreSQL: Only change adapters/repository/memory → adapters/repository/postgres
//    - Change DI → Wire: Only change this main.go file
//
// THIS IS HEXAGONAL ARCHITECTURE + INVERSION OF CONTROL IN ACTION!

// PRACTICE EXERCISES:
// ===================
// 1. Add logging middleware to the Gin router
// 2. Add a new adapter (e.g., CLI adapter) that uses the same services
// 3. Implement a PostgreSQL repository adapter and swap it with in-memory
// 4. Add authentication middleware and a user service
// 5. Add request/response validation middleware
